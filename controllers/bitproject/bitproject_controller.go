/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package bitproject

import (
	"context"
	"errors"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/controllers/bitproject/decorators"
	"github.com/bit/project-operator/pkg/mail"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	wq "k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"
)

// BITProjectReconciler reconciles a BITProject object
type BITProjectReconciler struct {
	client.Client
	Log            logr.Logger
	PrintPatchData bool
}

//+kubebuilder:rbac:groups=project.example.com,resources=bitprojects,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=project.example.com,resources=bitprojects/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=project.example.com,resources=bitprojects/finalizers,verbs=update
//+kubebuilder:rbac:groups="",resources=namespaces;limitranges;resourcequotas,verbs=create;delete;get;list;patch;update;watch
//+kubebuilder:rbac:groups=monitoring.coreos.com,resources=prometheusrules,verbs=create;delete;get;list;patch;update;watch
//+kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=roles;rolebindings;clusterroles;clusterrolebindings,verbs=create;delete;get;list;patch;update;watch

func (r *BITProjectReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	sp := &v2.BITProject{ObjectMeta: metav1.ObjectMeta{Namespace: req.Namespace, Name: req.Name}}
	err := r.Get(ctx, req.NamespacedName, sp)

	if err != nil {
		if apierrors.IsNotFound(err) {
			return reconcile.Result{}, nil
		}
		return reconcile.Result{}, err
	}

	// Check if the bit project instance is marked to be deleted, which is
	// indicated by the deletion timestamp being set.
	if sp.GetDeletionTimestamp() != nil {
		if controllerutil.ContainsFinalizer(sp, decorators.BitProjectFinalizer) {

			// Remove bitProjectFinalizer. Once all finalizers have been
			// removed, the object will be deleted.
			controllerutil.RemoveFinalizer(sp, decorators.BitProjectFinalizer)
			err := r.Update(ctx, sp)
			if err != nil {
				return ctrl.Result{}, err
			}

			// Run finalization logic for bitProjectFinalizer.
			r.finalizeBitProject(ctx, req)
		}
		return ctrl.Result{}, nil
	}

	// context shared over all steps
	dc := decorators.Start(ctx, r.Log, r.Client)

	// Add finalizer for this CR
	if decorators.AddFinalizer(sp) {
		err = r.Update(ctx, sp)
		if err != nil {
			return ctrl.Result{}, err
		}
		// return and have the project re-reconciled, we can not update metadata and status in the same run
		return ctrl.Result{}, nil
	}

	// Bit Project Configuration
	// context only for this step
	errs := dc.ForDecorator(nil).WithInitializers(decorators.BITProjectConfiguration).RunWithProject(sp, r.runInitializers).Errors()
	if len(errs) > 0 {
		return reconcile.Result{}, errs[0]
	}

	pc := &v2.BITProjectConfiguration{}
	err = retry.OnError(retry.DefaultRetry, func(err error) bool {
		return apierrors.IsNotFound(err)
	}, func() error {
		return r.Get(ctx, types.NamespacedName{Name: req.Namespace}, pc)
	})
	if err != nil {
		return reconcile.Result{}, err
	}

	// Bit Project
	// context only for this step
	errs = dc.ForDecorator(pc).WithInitializers(decorators.BITProject).RunWithProject(sp, r.runInitializers).Errors()
	if len(errs) > 0 {
		return reconcile.Result{}, errs[0]
	}

	err = retry.OnError(retry.DefaultRetry, func(err error) bool {
		return errors.Is(err, &noStatusError{})
	}, func() error {
		// reload bit project
		err = r.Get(ctx, req.NamespacedName, sp)
		if err != nil {
			return err
		}
		if sp.Status == nil {
			return &noStatusError{}
		}
		return nil
	})

	if err != nil {
		return reconcile.Result{}, err
	}

	// process other resources
	// context only for this step
	newProject := dc.ForDecorator(pc).WithInitializers(decorators.Initializers()...).RunWithProject(sp, r.runInitializers).IsNewProject()

	if newProject {
		mail.NamespaceCreated(sp)
	}

	return ctrl.Result{}, nil
}

func (r *BITProjectReconciler) finalizeBitProject(ctx context.Context, req ctrl.Request) {
	r.Log.WithValues(
		"kind", "BITProject",
		"namespace", req.Namespace,
		"name", req.Namespace,
	).Info("finalizing")

	if err := r.Delete(ctx, &v2.BITProjectConfiguration{ObjectMeta: metav1.ObjectMeta{Name: req.Namespace}}); err == nil {
		r.Log.WithValues(
			"kind", "BITProjectConfiguration",
			"name", req.Namespace,
		).Info("deleted")
	}

	if err := r.Delete(ctx, &v2.BITProjectRequest{ObjectMeta: metav1.ObjectMeta{Name: req.Namespace}}); err == nil {
		r.Log.WithValues(
			"kind", "BITProjectRequest",
			"name", req.Namespace,
		).Info("deleted")
	}

	if err := r.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: req.Namespace}}); err == nil {
		r.Log.WithValues(
			"kind", "Namespace",
			"name", req.Namespace,
		).Info("deleted")
	}
}

func (r *BITProjectReconciler) runInitializers(ctx context.Context, l logr.Logger, sp *v2.BITProject, initializers ...decorators.Initializer) {
	for _, init := range initializers {
		init(ctx, sp)
	}

	for _, u := range decorators.GetWork(ctx).Updates {
		err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
			// keep a clean clone for replace use-case
			clone := u.O.DeepCopyObject().(client.Object)
			loaded := u.O
			err := r.Get(ctx, types.NamespacedName{Namespace: loaded.GetNamespace(), Name: loaded.GetName()}, loaded)

			switch {
			case apierrors.IsNotFound(err):
				// Create
				decorators.InitLabels(loaded)
				toCreate := u.Decorate(ctx, sp.Status, loaded)
				if toCreate == nil {
					// decoration was not successful - error should be added in context
					return nil
				}
				if !u.UseStatus {
					return r.create(ctx, l, u, toCreate)
				}
				return nil
			case err == nil:
				// Update
				patch := client.MergeFrom(loaded.DeepCopyObject())
				decorators.InitLabels(loaded)
				toUpdate := u.Decorate(ctx, sp.Status, loaded)

				if toUpdate == nil {
					// decoration was not successful - error should be added in context
					return nil
				}
				// check if the struct has changed
				patchData, err := patch.Data(toUpdate)
				if err != nil {
					return err
				}
				if len(patchData) > 2 {
					if u.Replace {
						return r.updateReplace(ctx, l, sp, u, clone, patchData)
					}
					return r.update(ctx, l, u, toUpdate, patchData)
				}
				return nil
			default:
				return err
			}
		})
		if err != nil {
			decorators.AddError(ctx, u.O, "error applying resource", err)
		}
	}
	for kind, d := range decorators.GetWork(ctx).Deletes {
		if err := r.Delete(ctx, d); err != nil {
			if !apierrors.IsNotFound(err) {
				decorators.AddError(ctx, d, "error deleting resource", err)
			}
		} else {
			l.WithValues("kind", kind, "namespace", d.GetNamespace(), "name", d.GetName()).Info("deleted")
		}
	}
	for _, e := range decorators.GetWork(ctx).Errors {
		e.LogTo(l)
	}
}

func (r *BITProjectReconciler) create(ctx context.Context, l logr.Logger, u *decorators.Update, o client.Object) error {
	if err := r.Create(ctx, o); err != nil {
		return err
	}
	l.WithValues("kind", u.Kind(), "namespace", u.O.GetNamespace(), "name", u.O.GetName()).Info("created")
	return nil
}

func (r *BITProjectReconciler) update(ctx context.Context, l logr.Logger, u *decorators.Update, o client.Object, patch []byte) error {
	var err error
	if u.UseStatus {
		err = r.Status().Update(ctx, o)
	} else {
		err = r.Update(ctx, o)
	}
	if err != nil {
		return err
	}
	logger := l.WithValues("kind", u.Kind(), "namespace", u.O.GetNamespace(), "name", u.O.GetName())
	if r.PrintPatchData {
		logger = logger.WithValues("patch", string(patch))
	}
	logger.Info("updated")
	return nil
}

func (r *BITProjectReconciler) updateReplace(ctx context.Context, l logr.Logger, sp *v2.BITProject, u *decorators.Update, o client.Object, patch []byte) error {
	if err := r.Delete(ctx, o); err != nil {
		return err
	}

	decorators.InitLabels(o)
	toCreate := u.Decorate(ctx, sp.Status, o)
	if toCreate == nil {
		// decoration was not successful - error should be added in context
		return nil
	}

	if err := r.Create(ctx, toCreate); err != nil {
		return err
	}
	logger := l.WithValues("kind", u.Kind(), "namespace", u.O.GetNamespace(), "name", u.O.GetName())
	if r.PrintPatchData {
		logger = logger.WithValues("patch", string(patch))
	}
	logger.Info("replaced")
	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *BITProjectReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v2.BITProject{}).
		// changes on project configuration wil be propagated to project
		Watches(&source.Kind{Type: &v2.BITProjectConfiguration{}}, &handler.Funcs{
			CreateFunc:  func(e event.CreateEvent, q wq.RateLimitingInterface) { addProject(e.Object, q) },
			DeleteFunc:  func(e event.DeleteEvent, q wq.RateLimitingInterface) { addProject(e.Object, q) },
			UpdateFunc:  func(e event.UpdateEvent, q wq.RateLimitingInterface) { addProject(e.ObjectNew, q) },
			GenericFunc: func(e event.GenericEvent, q wq.RateLimitingInterface) { addProject(e.Object, q) },
		}).
		Complete(r)
}

func addProject(o client.Object, q wq.RateLimitingInterface) {
	if o == nil {
		return
	}
	q.Add(reconcile.Request{NamespacedName: types.NamespacedName{
		Name:      o.GetName(),
		Namespace: o.GetName(),
	}})
}

type noStatusError struct{}

func (e *noStatusError) Error() string {
	return "no status yet"
}
