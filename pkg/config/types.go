package config

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"reflect"
	"text/template"

	"github.com/bit/project-operator/pkg/alerting"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v2"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

//+kubebuilder:skip
type Config struct {
	InternalConfig               `yaml:",inline" validate:"required"`
	defaultNodeSelectorTemplate  *template.Template `yaml:"-"`
	requiredNodeSelectorTemplate *template.Template `yaml:"-"`
	resourceTemplates            map[string]string  `yaml:"-"`
}

// InternalConfig config yaml struct
//+kubebuilder:object:generate=true
type InternalConfig struct {
	ClusterName  string       `json:"clusterName" validate:"required"`
	NodeSelector NodeSelector `json:"nodeSelector" validate:"required"`
	ClusterRoles ClusterRoles `json:"clusterRoles,omitempty"`
	BreakGlass   BreakGlass   `json:"breakGlass" validate:"required"`
	MailConfig   MailConfig   `json:"mail" validate:"required"`
	Resources    Resources    `json:"resources" validate:"required"`
	Alerting     Alerting     `json:"alerting" validate:"required"`
}

//+kubebuilder:object:generate=true
type ClusterRoles struct {
	DefaultEdit string                       `json:"defaultEdit" validate:"required"`
	DefaultView string                       `json:"defaultView" validate:"required"`
	EditRoles   map[string]ClusterRoleConfig `json:"editRoles" validate:"min=1"`
	ViewRoles   map[string]ClusterRoleConfig `json:"ViewRoles" validate:"min=1"`
}

func (cr *ClusterRoles) GetFromRoles() (map[string]bool, map[string]bool) {
	edit := make(map[string]bool)
	view := make(map[string]bool)
	for _, r := range cr.EditRoles {
		edit[r.From] = true
	}
	for _, r := range cr.ViewRoles {
		view[r.From] = true
	}
	return edit, view
}

//+kubebuilder:object:generate=true
type ClusterRoleConfig struct {
	From              string              `json:"from"`
	AdditionalRules   []rbacv1.PolicyRule `json:"additionalRules"`
	ExcludedResources []ExcludedResource  `json:"excludedResources"`
}

//+kubebuilder:object:generate=true
type NodeSelector struct {
	DefaultTemplate  string `json:"defaultTemplate" validate:"required"`
	RequiredTemplate string `json:"requiredTemplate"`
}

//+kubebuilder:object:generate=true
type ExcludedResource struct {
	APIGroup string `json:"apiGroup"`
	Resource string `json:"resource"`
}

//+kubebuilder:object:generate=true
type BreakGlass struct {
	Duration     metav1.Duration `json:"duration"`
	RetainErrors metav1.Duration `json:"retainErrors"`
}

//+kubebuilder:object:generate=true
type MailConfig struct {
	Enabled   bool   `json:"enabled"`
	Host      string `json:"host" validate:"required_if=Enabled true"`
	Port      int    `json:"port" validate:"required_if=Enabled true"`
	Sender    string `json:"sender" validate:"required_if=Enabled true|email"`
	User      string `json:"-"`
	Password  string `json:"-"`
	Helpdesk  string `json:"helpdesk" validate:"required_if=Enabled true|email"`
	templates map[string]string
}

//+kubebuilder:object:generate=true
type Resources struct {
	Pod               resources.PodResources       `json:"pod"`
	Container         resources.ContainerResources `json:"container"`
	Project           resources.ProjectResources   `json:"project"`
	UserProjectLimits resources.ProjectResources   `json:"userProjectLimits"`
	Storage           resources.StorageResources   `json:"storage"`
	Object            resources.ObjectCount        `json:"object"`
}

//+kubebuilder:object:generate=true
type Alerting struct {
	Severity  alerting.Severity  `json:"severity"`
	RespType  alerting.RespType  `json:"respType"`
	AlarmType alerting.AlarmType `json:"alarmType"`
}

func (c *MailConfig) RenderTemplate(name string, data interface{}) (string, error) {
	t, ok := c.templates[name]
	if !ok {
		return "", fmt.Errorf("mail template %q not found", name)
	}
	tmpl, err := template.New(name).Parse(t)
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return "", err
	}

	return out.String(), nil
}

func (c *MailConfig) readCredentials() error {
	if !c.Enabled {
		return nil
	}
	path := defaultMailCredentialsPath
	if p, ok := os.LookupEnv(envMailServerSecretPath); ok {
		path = p
	}

	user, err := ioutil.ReadFile(filepath.Join(path, mailUsername))
	if err != nil {
		return fmt.Errorf("error reading mail username from %q: %s", filepath.Join(path, mailUsername), err.Error())
	}
	pass, err := ioutil.ReadFile(filepath.Join(path, mailPassword))
	if err != nil {
		return fmt.Errorf("error reading mail password from %q: %s", filepath.Join(path, mailPassword), err.Error())
	}
	c.User = string(user)
	c.Password = string(pass)

	return nil
}

func (c *InternalConfig) Validate() error {
	validate := validator.New()
	return validate.Struct(c)
}

func (c *Config) Validate() error {
	return c.InternalConfig.Validate()
}

func (c *Config) DefaultNodeSelector(project interface{}) (map[string]string, error) {
	return c.parseMap(c.defaultNodeSelectorTemplate, project)
}

func (c *Config) ApplyRequiredNodeSelector(project interface{}, currentSelector map[string]string) (map[string]string, error) {
	selector, err := c.parseMap(c.requiredNodeSelectorTemplate, project)
	if err != nil {
		return nil, err
	}

	for k, v := range selector {
		currentSelector[k] = v
	}

	return currentSelector, nil
}

func (c *Config) parseMap(tmpl *template.Template, project interface{}) (map[string]string, error) {
	var out bytes.Buffer
	if err := tmpl.Execute(&out, project); err != nil {
		return nil, err
	}

	selector := make(map[string]string)
	if err := yaml.Unmarshal(out.Bytes(), selector); err != nil {
		return nil, err
	}
	return selector, nil
}

func (c *Config) Equals(other *Config) bool {
	return other != nil && reflect.DeepEqual(c.InternalConfig, other.InternalConfig)
}

func (c *Config) Clone() *Config {
	icClone := currentConfig.InternalConfig.DeepCopy()
	return &Config{
		InternalConfig:               *icClone,
		defaultNodeSelectorTemplate:  currentConfig.defaultNodeSelectorTemplate,
		requiredNodeSelectorTemplate: currentConfig.requiredNodeSelectorTemplate,
		resourceTemplates:            currentConfig.resourceTemplates,
	}
}
