//+kubebuilder:object:generate=true
package resources

import (
	"fmt"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// ContainerResources Container Resources
type ContainerResources struct {
	// +optional
	Min Resources `json:"min"`
	// +optional
	Max Resources `json:"max"`
	// +optional
	Default Resources `json:"default"`
	// +optional
	DefaultRequest Resources `json:"defaultRequest"`
}

// ProjectResources project Resources
type ProjectResources struct {
	Max Resources `json:"max" valid:"required"`
}

// StorageResources storage resource limits
type StorageResources struct {
	// MaxTotalStorage the max total storage per namespace
	// +optional
	MaxTotalStorage string `json:"maxTotalStorage" valid:"optional,matches(^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$)"`
	// MaxPvcStorage the max storage per pvc
	// +optional
	MaxPvcStorage string `json:"maxPvcStorage" valid:"optional,matches(^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$)"`
	// MaxPvc the max number of allowed persistent volume claims
	// +optional
	MaxPvc *uint64 `json:"maxPvc" valid:"optional,matches([0-9]+)"`

	// Classes storage class wise resource definitions
	// +optional
	Classes StorageClasses `json:"classes,omitempty"`
}

// PodResources pod resources
type PodResources struct {
	Min Resources `json:"min"`
	Max Resources `json:"max"`
}

// Resources project resources
type Resources struct {

	//+kubebuilder:validation:Pattern="^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$"
	Memory string `json:"memory,omitempty"`

	//+kubebuilder:validation:Pattern="^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$"
	CPU string `json:"cpu,omitempty"`
}

// StorageClasses storage classes
type StorageClasses map[string]uint64

// ObjectCount object counts
type ObjectCount struct {
	Max map[string]uint32 `json:"max" valid:"required"`
}

// GenericResourceList list of generic resources
type GenericResourceList []GenericResourceID

func (in GenericResourceList) Sort() {
	sort.Slice(in, func(i, j int) bool {
		return in[i].Key() > in[j].Key()
	})
}

// GenericResourceID defines the observed state of ProjectProvisioning
type GenericResourceID struct {
	Group   string `json:"group"`
	Version string `json:"version"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
}

// Key generate a key for this generic resource
func (in *GenericResourceID) Key() string {
	return strings.Join([]string{in.Group, in.Version, in.Kind, in.Name}, "#")
}

func (in *GenericResourceID) ToObject(namespace string) client.Object {
	var us runtime.Unstructured = &unstructured.Unstructured{}
	us.SetUnstructuredContent(map[string]interface{}{
		"apiVersion": fmt.Sprintf("%s/%s", in.Group, in.Version),
		"kind":       in.Kind,
		"metadata": map[string]interface{}{
			"name":      in.Name,
			"namespace": namespace,
		},
	})
	return us.(client.Object)
}

// GenericResourceIDFor get a GenericResource ID for the given object
func GenericResourceIDFor(res client.Object) GenericResourceID {
	return GenericResourceID{
		Group:   res.GetObjectKind().GroupVersionKind().Group,
		Version: res.GetObjectKind().GroupVersionKind().Version,
		Kind:    res.GetObjectKind().GroupVersionKind().Kind,
		Name:    res.GetName(),
	}
}
