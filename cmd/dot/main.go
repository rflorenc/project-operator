package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/controllers/bitproject/decorators"
	"github.com/bit/project-operator/pkg/test"
	"github.com/go-logr/logr"
	"github.com/goccy/go-graphviz"
	"github.com/goccy/go-graphviz/cgraph"
	zap2 "go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

const (
	// https://graphviz.gitlab.io/doc/info/colors.html
	colorNamespaced    = "darkolivegreen3"
	colorSharedCluster = "gray"
	colorOwnCluster    = "cornflowerblue"
)

var (
	log = ctrl.Log.WithName("setup")
)

func init() {
	encCfg := zap2.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	opts := zap.Options{
		Encoder: zapcore.NewConsoleEncoder(encCfg),
	}
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
}

func main() {
	generateLegend()
	generateManagedResources()

	renderPNG()
}

func renderPNG() {

	var files []string
	err := filepath.Walk("doc", func(path string, info os.FileInfo, err error) error {
		if filepath.Ext(path) == ".dot" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		log.Error(err, "")
		return
	}
	for _, file := range files {
		renderFile(filepath.ToSlash(file))
	}

}

func renderFile(file string) {
	graph, err := graphviz.ParseFile(file)
	if err != nil {
		log.Error(err, "")
		return
	}
	log.WithValues("name", file).Info("render dot file")
	g := graphviz.New()
	defer close(graph, g)
	_ = g.RenderFilename(graph, graphviz.PNG, strings.ReplaceAll(file, ".dot", ".png"))
}

func generateLegend() {
	fileName := "doc/managed-resources-legend.dot"
	log.WithValues("name", fileName).Info("generate legend")
	g := graphviz.New()
	graph, err := g.Graph()
	if err != nil {
		log.Error(err, "")
		return
	}
	defer close(graph, g)
	newNode(graph, colorSharedCluster, "Cluster Scoped - shared")
	newNode(graph, colorNamespaced, "Namespaced")
	newNode(graph, colorOwnCluster, "Cluster Scoped - owned")

	_ = g.RenderFilename(graph, graphviz.XDOT, fileName)

}

func generateManagedResources() {
	fileName := "doc/managed-resources.dot"
	log.WithValues("name", fileName).Info("generate managed resources diagram")
	test.InitTestConfig()
	client := fake.NewClientBuilder().WithScheme(runtime.NewScheme()).Build()

	dc := decorators.Start(context.TODO(), log, client)
	name := "my-project"
	sp := test.BITProject(name)
	pc := test.BITProjectConfiguration(name)

	g := graphviz.New()
	graph, err := g.Graph()

	if err != nil {
		log.Error(err, "")
		return
	}
	prNode := newNode(graph, colorOwnCluster, "BITProjectRequest\\n%q", name)
	spNode := newNode(graph, colorNamespaced, "BITProject\\n%q", name)
	pcNode := newNode(graph, colorOwnCluster, "BITProjectConfiguration\\n%q", name)

	prE := newEdge(graph, prNode, spNode, "projectrequest -> project")
	prE.SetStyle(cgraph.DottedEdgeStyle)

	newEdge(graph, pcNode, spNode, "projectconfiguration -> project")

	_ = dc.ForDecorator(pc).WithInitializers(decorators.Initializers()...).RunWithProject(sp, runInitializers(graph, spNode)).Errors()

	defer close(graph, g)

	_ = g.RenderFilename(graph, graphviz.XDOT, fileName)
}
func runInitializers(graph *cgraph.Graph, spNode *cgraph.Node) func(ctx context.Context, l logr.Logger, sp *v2.BITProject, initializers ...decorators.Initializer) {
	return func(ctx context.Context, l logr.Logger, sp *v2.BITProject, initializers ...decorators.Initializer) {
		for _, init := range initializers {
			init(ctx, sp)
		}

		var nsNode *cgraph.Node
		nodes := make(map[string]*cgraph.Node)

		for _, u := range decorators.GetWork(ctx).Updates {
			var kind string
			if t := reflect.TypeOf(u.O); t.Kind() == reflect.Ptr {
				kind = t.Elem().Name()
			} else {
				kind = t.Name()
			}
			_ = u.Decorate(ctx, sp.Status, u.O)
			n := newNode(graph, colorNamespaced, "%s\\n%q", kind, u.O.GetName())
			if n != nil {
				if _, ok := u.O.(*corev1.Namespace); ok {
					nsNode = n
					newEdge(graph, spNode, nsNode, "project -> namespace")
				} else {
					nodes[kind+""+u.O.GetName()] = n
					if rb, ok := u.O.(*rbacv1.RoleBinding); ok {
						rbn := newNode(graph, colorNamespaced, "%s\\n%q", rb.RoleRef.Kind, rb.RoleRef.Name)
						if rb.RoleRef.Kind == "ClusterRole" {
							rbn.SetColor(colorSharedCluster)
						}
						newEdge(graph, n, rbn, "rolebinding %s", rb.Name)
					}
				}
			}
		}

		for k, node := range nodes {
			newEdge(graph, node, nsNode, "%s -> ns", k)
		}
	}
}

func newEdge(graph *cgraph.Graph, from *cgraph.Node, to *cgraph.Node, label string, labelParams ...interface{}) *cgraph.Edge {
	e, _ := graph.CreateEdge(fmt.Sprintf(label, labelParams...), from, to)
	return e
}

func newNode(graph *cgraph.Graph, color string, label string, labelParams ...interface{}) *cgraph.Node {
	n, _ := graph.CreateNode(fmt.Sprintf(label, labelParams...))
	n.SetStyle(cgraph.FilledNodeStyle)
	n.SetColor(color)
	return n
}

func close(graph *cgraph.Graph, g *graphviz.Graphviz) {
	if err := graph.Close(); err != nil {
		log.Error(err, "")
	}
	_ = g.Close()
}
