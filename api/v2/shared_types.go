package v2

import (
	"sort"

	"github.com/bit/project-operator/pkg/resources"
	"k8s.io/apimachinery/pkg/util/json"
)

// Classification data classification for this namespace
// +kubebuilder:validation:Enum=C1;C2;C3;C3+;PCI
type Classification string

// EMailType email address type
//+kubebuilder:validation:Format=email
type EMailType string

// EMailsType email address list type
// +kubebuilder:validation:MinItems=1
// +listType=array
type EMailsType []EMailType

// OptionalEMailsType email address list type
// +kubebuilder:validation:MinItems=0
// +listType=array
type OptionalEMailsType []EMailType

func (e EMailsType) Strings() []string {
	var strings []string
	for _, s := range e {
		strings = append(strings, string(s))
	}
	return strings
}

// ServiceCodeType service code type
//+kubebuilder:validation:Pattern="^[A-Z0-9]{4}$"
type ServiceCodeType string

// OrgGroupConfig orgGroup config array
// +kubebuilder:validation:MinItems=1
// +listType=array
type OrgGroupConfig []OrgGroup

func (in OrgGroupConfig) Sort() {
	sort.Slice(in, func(i, j int) bool {
		return in[i].Name > in[j].Name
	})
	for _, orgGroup := range in {
		sort.Strings(orgGroup.Instances)
	}
}

func (in OrgGroupConfig) ToDiscovery(name string) *Discovery {
	tc := in.DeepCopy()
	tc.Sort()
	for i := range tc {
		if tc[i].Name == "" {
			tc[i].Name = name
		}
	}
	return &Discovery{tc}
}

type Discovery struct {
	Applications OrgGroupConfig `json:"applications"`
}

func (d *Discovery) JSON() string {
	b, _ := json.Marshal(d)
	return string(b)
}

// OrgGroup orgGroup config
type OrgGroup struct {
	ID string `json:"id"`
	// +optional
	Name string `json:"name,omitempty"`
	// +optional
	//+kubebuilder:validation:Pattern="^[A-Z]{2,}$"
	Environment string `json:"environment,omitempty"`
	// +listType=set
	// +nullable
	Instances []string `json:"instances,omitempty"`
}

// Access access config
type Access struct {
	// EditGroups Project editor groups
	//+kubebuilder:validation:MinItems=1
	//+listType=atomic
	Editors []Actor `json:"editors"`

	// ViewGroups Project view groups
	//+optional
	//+kubebuilder:validation:MinItems=0
	//+listType=atomic
	Viewers []Actor `json:"viewers,omitempty"`
}

// ActorType actor types
//+kubebuilder:validation:Enum=Group;User;ServiceAccount
type ActorType string

var (
	ActorTypeGroup          ActorType = "Group"
	ActorTypeUser           ActorType = "User"
	ActorTypeServiceAccount ActorType = "ServiceAccount"
	ActorTypeEmpty          ActorType = ""
)

type Actor struct {
	Name string `json:"name"`
	//+optional
	Namespace string `json:"namespace"`
	//+optional
	Kind ActorType `json:"kind,omitempty"`
}

type BITProjectStatusResources struct {
	Pod       resources.PodResources       `json:"pod"`
	Container resources.ContainerResources `json:"container"`
	Project   resources.ProjectResources   `json:"project"`
	Storage   resources.StorageResources   `json:"storage"`
	Object    resources.ObjectCount        `json:"object"`
}

type BITProjectSpecResources struct {
	Project resources.ProjectResources `json:"project"`
}

type BITProjectConfigurationSpecResources struct {
	Object resources.ObjectCount `json:"object"`
	//+optional
	//+nullable
	Pod *resources.PodResources `json:"pod,omitempty"`
	//+optional
	//+nullable
	Container *resources.ContainerResources `json:"container,omitempty"`
	//+optional
	//+nullable
	Project *resources.ProjectResources `json:"project,omitempty"`
	//+optional
	//+nullable
	Storage *resources.StorageResources `json:"storage,omitempty"`
}

type ClusterRoles struct {
	Edit string `json:"edit"`
	View string `json:"view"`
}
