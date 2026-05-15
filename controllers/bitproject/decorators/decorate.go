package decorators

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type DecorateResult string

const (
	labelOpenShiftGeneratedByKey   = "openshift.io/generated-by"
	LabelOpenShiftGeneratedByValue = "project-operator.project.example.com"
	BitProjectFinalizer            = LabelOpenShiftGeneratedByValue + "/finalizer"
)

var (
	resourceInitializers []Initializer
)

func addToProjectResources(i func(context.Context, *v2.BITProject)) {
	resourceInitializers = append(resourceInitializers, i)
}

func Initializers() []Initializer {
	return resourceInitializers
}

// InitLabels init the labels and add manged by label
func InitLabels(o client.Object) {
	// generic Objects (unstructured) need the whole map to be replaced; accessing the getter does not update the map
	l := o.GetLabels()
	if l == nil {
		l = make(map[string]string)
	}
	l[labelOpenShiftGeneratedByKey] = LabelOpenShiftGeneratedByValue
	o.SetLabels(l)
}
