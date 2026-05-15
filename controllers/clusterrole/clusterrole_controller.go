/*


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

package clusterrole

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/bit/project-operator/pkg/config"
	"github.com/go-logr/logr"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	// ClusterRoleEdit the default edit clusterrole
	ClusterRoleEdit = "edit"
	// ClusterRoleView the default view clusterrole
	ClusterRoleView = "view"
)

// ClusterRoleReconciler reconciles a ClusterRole object
type ClusterRoleReconciler struct {
	client.Client
	Log                 logr.Logger
	lastResourceVersion map[string]int
	roleFilter          *filter
}

// +kubebuilder:rbac:groups=authorization.openshift.io;rbac.authorization.k8s.io,resources=clusterroles,verbs=get;list;watch;create;update;patch;delete

// Reconcile reconcile clusterroles
func (r *ClusterRoleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("clusterrole", req.NamespacedName)

	// Fetch the ClusterRole instance
	cr := &rbacv1.ClusterRole{}
	err := r.Get(ctx, req.NamespacedName, cr)
	if err != nil {
		if errors.IsNotFound(err) {
			return reconcile.Result{}, nil
		}
		// Error reading the object
		return reconcile.Result{}, err
	}

	rv, err := strconv.Atoi(cr.ResourceVersion)
	if err == nil && rv <= r.lastResourceVersion[cr.Name] {
		// ignore same version
		log.WithValues("resourceVersion", rv).V(4).Info("ignore same resource version")
		return reconcile.Result{}, nil
	}

	// remember resource version
	r.lastResourceVersion[cr.Name] = rv

	cfg := config.GetConfig()

	edit, view := cfg.ClusterRoles.GetFromRoles()

	if edit[cr.Name] {
		if err = r.synchronizeRoles(ctx, log, cr, cfg.ClusterRoles.EditRoles); err != nil {
			return reconcile.Result{}, err
		}
	}
	if view[cr.Name] {
		if err = r.synchronizeRoles(ctx, log, cr, cfg.ClusterRoles.ViewRoles); err != nil {
			return reconcile.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *ClusterRoleReconciler) synchronizeRoles(ctx context.Context, log logr.Logger, cr *rbacv1.ClusterRole, roles map[string]config.ClusterRoleConfig) error {
	for name := range roles {
		// store loop var locally
		crc := roles[name]

		if cr.Name == crc.From {
			// get clusterrole
			crBitEdit := &rbacv1.ClusterRole{}
			err := r.Get(context.TODO(), types.NamespacedName{Name: name}, crBitEdit)
			if err != nil && !errors.IsNotFound(err) {
				return nil
			}

			// update role
			excluded := r.syncRole(cr.DeepCopy(), crBitEdit, name, crc)

			err = r.Create(ctx, crBitEdit)
			if err != nil && !errors.IsAlreadyExists(err) {
				err = r.Update(ctx, crBitEdit)
			}
			if err == nil {
				log.WithValues("from", crc.From, "resourceVersion", r.lastResourceVersion[cr.Name], "to", name, "excluded", excluded).
					Info("synchronized clusterrole")
			} else {
				log.WithValues("from", crc.From, "resourceVersion", r.lastResourceVersion[cr.Name], "to", name).
					Error(err, "Error synchronizing clusterrole")
			}
		}
	}
	return nil
}

func (r *ClusterRoleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Client = mgr.GetClient()
	r.lastResourceVersion = make(map[string]int)
	r.roleFilter = &filter{
		// define initial rules
		rolesToHandle: map[string]bool{ClusterRoleEdit: true, ClusterRoleView: true},
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&rbacv1.ClusterRole{}).
		WithEventFilter(r.roleFilter).
		Complete(r)
}

func (r *ClusterRoleReconciler) syncRole(edit *rbacv1.ClusterRole, bitedit *rbacv1.ClusterRole, name string, cr config.ClusterRoleConfig) []string {
	bitedit.ObjectMeta.Name = name

	allRules := edit.Rules
	var filteredRules []rbacv1.PolicyRule

	var allExcluded []string

	allRules = append(allRules, cr.AdditionalRules...)

	for _, rule := range allRules {

		filtered, excluded := r.filter(rule, cr)

		if len(filtered.Resources) > 0 {
			rule.Resources = filtered.Resources
			filteredRules = append(filteredRules, rule)
		}
		allExcluded = append(allExcluded, excluded...)
	}

	bitedit.Rules = filteredRules

	if bitedit.ObjectMeta.Annotations != nil {
		delete(bitedit.ObjectMeta.Annotations, "kubectl.kubernetes.io/last-applied-configuration")
	}

	exclMap := make(map[string]bool)
	for _, e := range allExcluded {
		exclMap[e] = true
	}
	allExcluded = []string{}
	for e := range exclMap {
		allExcluded = append(allExcluded, e)
	}
	sort.Strings(allExcluded)

	return allExcluded
}

// shouldAdd check if the resource should be added to bitedit
func (r *ClusterRoleReconciler) filter(rule rbacv1.PolicyRule, cr config.ClusterRoleConfig) (rbacv1.PolicyRule, []string) {

	for _, e := range cr.ExcludedResources {

		if contains(rule.APIGroups, e.APIGroup) {
			// group matches
			var excluded []string
			var filtered []string

			for _, r := range rule.Resources {
				if r == e.Resource {
					excluded = append(excluded, fmt.Sprintf("%s/%s", e.APIGroup, r))
				} else {
					filtered = append(filtered, r)
				}
			}
			rule.Resources = filtered

			return rule, excluded
		}
	}
	return rule, nil
}

func contains(list []string, item string) bool {
	for _, l := range list {
		if l == item {
			return true
		}
	}
	return false
}

type filter struct {
	rolesToHandle map[string]bool
}

func (f *filter) Create(createEvent event.CreateEvent) bool {
	return f.rolesToHandle[createEvent.Object.GetName()]
}

func (f *filter) Delete(_ event.DeleteEvent) bool {
	return false
}

func (f *filter) Update(updateEvent event.UpdateEvent) bool {
	return f.rolesToHandle[updateEvent.ObjectNew.GetName()]
}

func (f *filter) Generic(_ event.GenericEvent) bool {
	return false
}
