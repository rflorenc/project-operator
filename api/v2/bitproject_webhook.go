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

package v2

import (
	"errors"
	"fmt"

	"github.com/bit/project-operator/pkg/config"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// log is for logging in this package.
var bitprojectlog = logf.Log.WithName("bitproject-resource")

func (r *BITProject) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-project-example-com-v1-bitproject,mutating=true,failurePolicy=fail,sideEffects=None,groups=project.example.com,resources=bitprojects,verbs=create;update,versions=v1,name=mbitproject.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.Defaulter = &BITProject{}

// Default implements webhook.Defaulter so a webhook will be registered for the type
func (*BITProject) Default() {
}

//+kubebuilder:webhook:path=/validate-project-example-com-v1-bitproject,mutating=false,failurePolicy=fail,sideEffects=None,groups=project.example.com,resources=bitprojects,verbs=create;update,versions=v1,name=vbitproject.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.Validator = &BITProject{}

// ValidateCreate implements webhook.Validator so a webhook will be registered for the type
func (r *BITProject) ValidateCreate() error {
	bitprojectlog.V(4).Info("validate create", "name", r.Name)
	return r.Validate()
}

// ValidateUpdate implements webhook.Validator so a webhook will be registered for the type
func (r *BITProject) ValidateUpdate(old runtime.Object) error {
	bitprojectlog.V(4).Info("validate update", "name", r.Name)

	oldP := old.(*BITProject)
	if r.Spec.Classification != oldP.Spec.Classification {
		return errors.New("classification may not be changed")
	}

	return r.Validate()
}

func (r *BITProject) Validate() error {
	if r.Name != r.Namespace {
		return fmt.Errorf("only project name %q is allowed; current: %q", r.Namespace, r.Name)
	}

	cfg := config.GetConfig()

	if err := checkLimit(
		r.Spec.Resources.Project.Max.Memory,
		cfg.Resources.UserProjectLimits.Max.Memory,
		"project.max.memory"); err != nil {
		return err
	}
	if err := checkLimit(
		r.Spec.Resources.Project.Max.CPU,
		cfg.Resources.UserProjectLimits.Max.CPU,
		"project.max.cpu"); err != nil {
		return err
	}
	return nil
}

func checkLimit(curr string, max string, errorProperty string) error {
	cq, err := resource.ParseQuantity(curr)
	if err != nil {
		return err
	}
	mq, err := resource.ParseQuantity(max)
	if err != nil {
		return err
	}
	if cq.MilliValue() > mq.MilliValue() {
		return fmt.Errorf("%s %q must be <= %q", errorProperty, curr, max)
	}
	return nil
}

// ValidateDelete implements webhook.Validator so a webhook will be registered for the type
func (*BITProject) ValidateDelete() error {
	// not validated
	return nil
}
