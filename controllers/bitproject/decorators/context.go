package decorators

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/config"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type spContextType string
type Initializer func(context.Context, *v2.BITProject)
type Decorator func(context.Context, *v2.BITProjectStatus, client.Object) client.Object
type Runner func(ctx context.Context, l logr.Logger, sp *v2.BITProject, initializers ...Initializer)

func Start(ctx context.Context, log logr.Logger, r client.Reader) *decoratorContext {
	ctx = config.WithConfig(ctx)
	ctx = context.WithValue(ctx, logKey, log)
	ctx = context.WithValue(ctx, readerKey, r)
	ctx = context.WithValue(ctx, genericResourcesKey, &GenericResources{})
	return &decoratorContext{ctx: ctx}
}

type DecoratorContext interface {
	context.Context
	ForDecorator(pc *v2.BITProjectConfiguration) DecoratorContext
	WithInitializers(...Initializer) DecoratorContext
	RunWithProject(*v2.BITProject, Runner) DecoratorContext
	Errors() []*DecoratorError
	IsNewProject() bool
}

type decoratorContext struct {
	ctx          context.Context
	initializers []Initializer
}

func (dc *decoratorContext) Errors() []*DecoratorError {
	return GetWork(dc).Errors
}

func (dc *decoratorContext) IsNewProject() bool {
	return GetWork(dc).IsNewProject
}

func (dc *decoratorContext) RunWithProject(sp *v2.BITProject, run Runner) DecoratorContext {
	run(dc, Log(dc), sp, dc.initializers...)
	return dc
}

func (dc *decoratorContext) WithInitializers(initializers ...Initializer) DecoratorContext {
	return &decoratorContext{ctx: dc.Ctx(), initializers: initializers}
}

func (dc *decoratorContext) Deadline() (deadline time.Time, ok bool) {
	return dc.ctx.Deadline()
}

func (dc *decoratorContext) Done() <-chan struct{} {
	return dc.ctx.Done()
}

func (dc *decoratorContext) Err() error {
	return dc.ctx.Err()
}

func (dc *decoratorContext) Value(key interface{}) interface{} {
	return dc.ctx.Value(key)
}

func (dc *decoratorContext) Ctx() context.Context {
	return dc.ctx
}

const (
	logKey              spContextType = "log"
	workKey             spContextType = "work"
	readerKey           spContextType = "reader"
	projectConfigKey    spContextType = "projectConfig"
	genericResourcesKey spContextType = "genericResources"
)

func (dc *decoratorContext) ForDecorator(pc *v2.BITProjectConfiguration) DecoratorContext {

	ctx := context.WithValue(dc.ctx, projectConfigKey, pc)
	ctx = context.WithValue(ctx, workKey, &WorkItems{Deletes: make(map[string]client.Object)})

	return &decoratorContext{ctx: ctx}
}

type WorkItems struct {
	IsNewProject bool
	Updates      []*Update
	Deletes      map[string]client.Object
	Errors       []*DecoratorError
}

type GenericResources struct {
	loaded    bool
	resources map[resources.GenericResourceID]client.Object
	toDelete  []resources.GenericResourceID
}

type Update struct {
	Decorate  Decorator
	O         client.Object
	UseStatus bool
	Replace   bool
}

func (u *Update) Kind() string {
	return kindOf(u.O)
}

func kindOf(o client.Object) string {
	kind := o.GetObjectKind().GroupVersionKind().Kind
	if kind == "" {
		split := strings.Split(reflect.TypeOf(o).String(), ".")
		kind = split[len(split)-1]
	}
	return kind
}

type DecoratorError struct {
	Message   string
	Kind      string
	Name      string
	Namespace string
	Err       error
}

func (d DecoratorError) LogTo(l logr.Logger) {
	l.WithValues("kind", d.Kind, "namespace", d.Namespace, "name", d.Name).Error(d.Err, d.Message)
}

func (d DecoratorError) Error() string {
	return fmt.Sprintf("%s: %v", d.Message, d.Err)
}

func Log(ctx context.Context) logr.Logger {
	return ctx.Value(logKey).(logr.Logger)
}

func cfg(ctx context.Context) *config.Config {
	return config.From(ctx)
}

func loadGenericResources(ctx context.Context, sp *v2.BITProject) (map[resources.GenericResourceID]client.Object, error) {
	gr := ctx.Value(genericResourcesKey).(*GenericResources)
	if gr.loaded {
		return gr.resources, nil
	}
	res, err := config.From(ctx).GenericResources(sp)
	if err != nil {
		return nil, err
	}

	lastApplied := sp.Status.GetAppliedGenericResources()

	// clone the resources in the work cache
	gr.resources = make(map[resources.GenericResourceID]client.Object)
	for id, r := range res {
		gr.resources[id] = r.DeepCopyObject().(client.Object)
		delete(lastApplied, id.Key())
	}

	// delete all remaining from last applied
	for _, v := range lastApplied {
		gr.toDelete = append(gr.toDelete, v)
	}

	gr.loaded = true
	return res, nil
}

func getGenericResources(ctx context.Context) map[resources.GenericResourceID]client.Object {
	gr := ctx.Value(genericResourcesKey).(*GenericResources)
	return gr.resources
}

func getDeletableGenericResources(ctx context.Context) []resources.GenericResourceID {
	gr := ctx.Value(genericResourcesKey).(*GenericResources)
	return gr.toDelete
}

func getGenericResourceFor(ctx context.Context, o client.Object) client.Object {
	gr := ctx.Value(genericResourcesKey).(*GenericResources)
	return gr.resources[resources.GenericResourceIDFor(o)]
}

func reader(ctx context.Context) client.Reader {
	return ctx.Value(readerKey).(client.Reader)
}

func pc(ctx context.Context) *v2.BITProjectConfiguration {
	return ctx.Value(projectConfigKey).(*v2.BITProjectConfiguration)
}

func addUpdate(ctx context.Context, object client.Object, decorate Decorator) {
	GetWork(ctx).Updates = append(GetWork(ctx).Updates, &Update{
		Decorate:  decorate,
		O:         object,
		UseStatus: false,
		Replace:   false,
	})
}

func addReplace(ctx context.Context, object client.Object, decorate Decorator) {
	GetWork(ctx).Updates = append(GetWork(ctx).Updates, &Update{
		Decorate:  decorate,
		O:         object,
		UseStatus: false,
		Replace:   true,
	})
}

func addStatusUpdate(ctx context.Context, object client.Object, decorate Decorator) {
	GetWork(ctx).Updates = append(GetWork(ctx).Updates, &Update{
		Decorate:  decorate,
		O:         object,
		UseStatus: true,
		Replace:   false,
	})
}

func addDelete(ctx context.Context, object client.Object) {
	GetWork(ctx).Deletes[kindOf(object)] = object
}

func setNewProject(ctx context.Context) {
	GetWork(ctx).IsNewProject = true
}

// AddError adds an error to the context
func AddError(ctx context.Context, object client.Object, msg string, err error) {
	GetWork(ctx).Errors = append(GetWork(ctx).Errors, &DecoratorError{
		Message:   msg,
		Name:      object.GetName(),
		Namespace: object.GetNamespace(),
		Kind:      kindOf(object),
		Err:       err,
	})
}

func GetWork(ctx context.Context) *WorkItems {
	return ctx.Value(workKey).(*WorkItems)
}
