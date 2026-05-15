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

package config

import (
	"context"
	"fmt"

	"github.com/bit/project-operator/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// ConfigReconciler reconciles a ConfigMap object
type ConfigReconciler struct {
	client.Reader
	Log logr.Logger
	nn  types.NamespacedName
}

//+kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch

// Reconcile config configmap and update the local config
func (r *ConfigReconciler) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return r.updateLocalConfig(ctx)
}

func (r *ConfigReconciler) updateLocalConfig(ctx context.Context) (ctrl.Result, error) {
	l := r.Log.WithValues("configmap", r.nn)
	l.Info("Processing config")
	// Fetch the project instance
	cm := &corev1.ConfigMap{}
	err := r.Get(ctx, r.nn, cm)
	if err != nil {
		// Error reading the object - requeue the req.
		l.Error(err, "Error updating config")
		return reconcile.Result{}, err
	}

	wasSet := config.IsSet()
	changed, err := config.Update(cm.Data)
	if err != nil {
		l.Error(err, "Error updating config")
		return reconcile.Result{}, err
	}

	if changed {
		if wasSet {
			l.Info("Config updated")
		} else {
			l.Info("Config loaded")
		}
	} else {
		l.Info("No changes")
	}

	return ctrl.Result{}, nil
}

// Start get initial config
func (r *ConfigReconciler) Start(ctx context.Context) error {
	_, err := r.updateLocalConfig(ctx)
	return err
}

// NeedLeaderElection run always
func (r *ConfigReconciler) NeedLeaderElection() bool {
	return false
}

// SetupWithManager sets up the controller with the Manager.
func (r *ConfigReconciler) SetupWithManager(mgr ctrl.Manager, namespace string, configName string) error {

	if namespace == "" {
		return fmt.Errorf("namespace must be defined")
	}
	if configName == "" {
		return fmt.Errorf("config ConfigMap name must be defined")
	}
	r.nn = types.NamespacedName{
		Namespace: namespace,
		Name:      configName,
	}

	if err := mgr.Add(r); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.ConfigMap{}).
		WithEventFilter(predicate.Funcs{
			CreateFunc:  func(e event.CreateEvent) bool { return r.isMyConfig(e.Object) },
			UpdateFunc:  func(e event.UpdateEvent) bool { return r.isMyConfig(e.ObjectNew) },
			DeleteFunc:  func(e event.DeleteEvent) bool { return false },
			GenericFunc: func(e event.GenericEvent) bool { return false },
		}).
		Complete(r)
}

func (r *ConfigReconciler) isMyConfig(o client.Object) bool {
	return o != nil &&
		o.GetNamespace() == r.nn.Namespace &&
		o.GetName() == r.nn.Name
}
