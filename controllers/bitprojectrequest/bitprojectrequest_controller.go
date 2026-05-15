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

package bitprojectrequest

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/controllers/bitproject/decorators"
	"github.com/bit/project-operator/pkg/config"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// BITProjectRequestReconciler reconciles a BITProjectRequest object
type BITProjectRequestReconciler struct {
	client.Client
	Log logr.Logger
}

//+kubebuilder:rbac:groups=project.example.com,resources=bitprojectrequests;bitprojectconfigurations,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=project.example.com,resources=bitprojectrequests/status;bitprojectconfigurations/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=project.example.com,resources=bitprojectrequests/finalizers;bitprojectconfigurations/finalizers,verbs=update

func (r *BITProjectRequestReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ctx = config.WithConfig(ctx)

	// Fetch the project instance
	pr := &v2.BITProjectRequest{}
	err := r.Get(ctx, req.NamespacedName, pr)

	if err != nil {
		if errors.IsNotFound(err) {
			// BITProjectRequest was deleted
			return reconcile.Result{}, nil
		}
		return reconcile.Result{}, err
	}

	if pr.Status.Status == v2.RequestStatusCreated {
		// nothing to do
		return ctrl.Result{}, nil
	}

	// Create an empty namespace if needed
	namespace := &corev1.Namespace{}
	err = r.Get(ctx, types.NamespacedName{Name: req.Name}, namespace)
	if err != nil {
		if !errors.IsNotFound(err) {
			return reconcile.Result{}, err
		}

		decorators.InitLabels(namespace)
		decorators.NewNamespace(req.Name, namespace)

		nl := r.Log.WithValues("kind", "Namespace", "name", req.Name)
		if err = r.Client.Create(ctx, namespace); err != nil {
			nl.Error(err, "Could not create Namespace")
			return reconcile.Result{}, err
		}
		nl.Info("created")
	}

	project := &v2.BITProject{}
	err = r.Get(ctx, types.NamespacedName{Namespace: req.Name, Name: req.Name}, project)
	if err != nil {
		if !errors.IsNotFound(err) {
			return reconcile.Result{}, err
		}
		nl := r.Log.WithValues(
			"kind", "BITProject",
			"namespace", req.Name,
			"name", req.Name,
		)

		sp := decorators.NewBITProject(ctx, pr)
		if err = r.Client.Create(ctx, sp); err != nil {
			nl.Error(err, "Could not create BITProject")
			return reconcile.Result{}, err
		}
		nl.Info("created")
	}

	pr.Status.Status = v2.RequestStatusCreated
	pr.Status.Processed = metav1.Now()

	err = r.Status().Update(ctx, pr)

	return ctrl.Result{}, err
}

// SetupWithManager sets up the controller with the Manager.
func (r *BITProjectRequestReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v2.BITProjectRequest{}).
		Complete(r)
}
