package test

import (
	"time"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/config"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/ghodss/yaml"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	defaultConfig = config.Config{
		InternalConfig: config.InternalConfig{
			ClusterName: "tst01",
			ClusterRoles: config.ClusterRoles{
				DefaultEdit: "bit-project-edit",
				DefaultView: "bit-project-view",
				EditRoles:   map[string]config.ClusterRoleConfig{"bit-project-edit": {}},
				ViewRoles:   map[string]config.ClusterRoleConfig{"bit-project-view": {}},
			},
			MailConfig: config.MailConfig{
				Enabled: false,
			},
			NodeSelector: config.NodeSelector{
				DefaultTemplate: `network.example.com/hsm: 'true'
node-role.kubernetes.io/worker: ''`,
				RequiredTemplate: "",
			},
			BreakGlass: config.BreakGlass{
				Duration:     metav1.Duration{Duration: 4 * time.Hour},
				RetainErrors: metav1.Duration{Duration: 72 * time.Hour},
			},
			Resources: config.Resources{
				UserProjectLimits: resources.ProjectResources{
					Max: resources.Resources{
						CPU:    "8",
						Memory: "16Gi",
					},
				},
			},
		},
	}
	// DefaultConfigString default config string
	DefaultConfigString string
)

func init() {
	b, _ := yaml.Marshal(defaultConfig.InternalConfig)
	DefaultConfigString = string(b)
}

func DefaultConfig() *config.Config {
	return defaultConfig.Clone()
}

func InitTestConfig() {
	_, _ = config.Update(map[string]string{config.ConfigName: DefaultConfigString})
}
func BITProjectRequest(name string) *v2.BITProjectRequest {
	return &v2.BITProjectRequest{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v2.BITProjectRequestSpec{
			Access:         v2.Access{},
			ContactEmails:  []v2.EMailType{"foo@bar.com"},
			Classification: "C1",
		},
	}
}

func BITProject(name string) *v2.BITProject {
	var maxPVC uint64 = 15
	return &v2.BITProject{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: name},
		Spec:       v2.BITProjectSpec{},
		Status: &v2.BITProjectStatus{
			ClusterRoles: v2.ClusterRoles{
				Edit: "bit-project-edit",
				View: "bit-project-view",
			},
			Resources: v2.BITProjectStatusResources{
				Project: resources.ProjectResources{
					Max: resources.Resources{CPU: "91", Memory: "92"},
				},
				Pod: resources.PodResources{
					Min: resources.Resources{CPU: "1", Memory: "2"},
					Max: resources.Resources{CPU: "3", Memory: "4"},
				},
				Container: resources.ContainerResources{
					Min:            resources.Resources{CPU: "5", Memory: "6"},
					Default:        resources.Resources{CPU: "7", Memory: "8"},
					DefaultRequest: resources.Resources{CPU: "9", Memory: "10"},
					Max:            resources.Resources{CPU: "11", Memory: "12"},
				},
				Storage: resources.StorageResources{
					MaxPvcStorage:   "13Gi",
					MaxTotalStorage: "14Gi",
					MaxPvc:          &maxPVC,

					Classes: map[string]uint64{"sc1": 16},
				},
				Object: resources.ObjectCount{
					Max: map[string]uint32{"pods": 7, "secrets": 8},
				},
			},
		},
	}
}

func BITProjectConfiguration(name string) *v2.BITProjectConfiguration {
	return &v2.BITProjectConfiguration{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v2.BITProjectConfigurationSpec{
			ClusterRoles: v2.ClusterRoles{
				Edit: "bit-project-edit",
				View: "bit-project-view",
			},
		},
	}
}
