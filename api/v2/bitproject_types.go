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
	"fmt"
	"sort"
	"strings"

	"github.com/bit/project-operator/pkg/alerting"
	"github.com/bit/project-operator/pkg/resources"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BITProjectSpec defines the desired state of BITProject
type BITProjectSpec struct {
	// DisplayName Project Displayname
	//+optional
	DisplayName string `json:"displayName"`

	// Description Project Description
	//+optional
	Description string `json:"description"`

	Classification Classification `json:"classification"`
	// ContactEmails a list of contact emails
	ContactEmails EMailsType `json:"contactEmails"`

	// Alerting alerting config
	Alerting AlertingSetup `json:"alerting"`

	// ServiceCode Project Service Code
	ServiceCode ServiceCodeType `json:"serviceCode"`

	Access   Access         `json:"access"`
	OrgGroup OrgGroupConfig `json:"orgGroup"`

	Logging Logging `json:"logging"`

	Resources BITProjectSpecResources `json:"resources"`
}

type Logging struct {
	EnabledForAllPods bool `json:"enabledForAllPods"`
	// +optional
	SplunkToken string `json:"splunkToken"`
	// +optional
	SplunkIndex string `json:"splunkIndex"`
}

type ProjectBreakGlass struct {
	Enabled bool `json:"enabled"`
	// +optional
	Duration               metav1.Duration    `json:"duration,omitempty"`
	NotificationRecipients OptionalEMailsType `json:"notificationRecipients,omitempty"`
}

// BITProjectStatus defines the observed state of BITProject
type BITProjectStatus struct {
	// ClusterRoles the cluster roles for this project
	ClusterRoles ClusterRoles `json:"clusterRoles"`

	// NodeSelector Project Node Selector
	NodeSelector map[string]string `json:"nodeSelector"`

	// DisplayName Project Displayname
	DisplayName string `json:"displayName"`

	// Description Project Description
	Description string `json:"description"`

	Classification Classification `json:"classification"`
	// ContactEmails a list of contact emails
	ContactEmails EMailsType `json:"contactEmails"`

	// Alerting alerting config
	Alerting AlertingSetup `json:"alerting"`

	// ServiceCode Project Service Code
	ServiceCode ServiceCodeType `json:"serviceCode"`

	Access   Access         `json:"access"`
	OrgGroup OrgGroupConfig `json:"orgGroup"`

	Logging Logging `json:"logging"`

	Resources BITProjectStatusResources `json:"resources"`

	// AppliedGenericResources lists which generic resources have been applied.
	// +optional
	// +nullable
	AppliedGenericResources resources.GenericResourceList `json:"appliedGenericResources,omitempty"`

	// AdditionalPolicyRules
	AdditionalPolicyRules map[string]rbacv1.PolicyRule `json:"additionalPolicyRules"`
}

// NodeSelectorString get the node selector as string
func (in *BITProjectStatus) NodeSelectorString() string {
	var sel []string
	for k, v := range in.NodeSelector {
		sel = append(sel, fmt.Sprintf("%s=%s", k, v))
	}
	sort.Strings(sel)
	return strings.Join(sel, ",")
}

// GetAppliedGenericResources get the current applied generic resources as map
func (in *BITProjectStatus) GetAppliedGenericResources() map[string]resources.GenericResourceID {
	m := make(map[string]resources.GenericResourceID)
	for _, gr := range in.AppliedGenericResources {
		m[gr.Key()] = gr
	}
	return m
}

//+kubebuilder:object:root=true
//+kubebuilder:resource:scope=Namespaced,shortName=sp
//+kubebuilder:subresource:status
//+kubebuilder:printcolumn:name="Status",type=string,JSONPath=`.status.status`
//+kubebuilder:printcolumn:name="Processed",type=date,JSONPath=`.status.processed`
//+kubebuilder:printcolumn:name="Classification",type=string,JSONPath=`.spec.classification`
//+kubebuilder:printcolumn:name="OrgGroup",type=string,JSONPath=`.spec.orgGroup`

// BITProject is the Schema for the bitprojects API
type BITProject struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BITProjectSpec    `json:"spec,omitempty"`
	Status *BITProjectStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// BITProjectList contains a list of BITProject
type BITProjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BITProject `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BITProject{}, &BITProjectList{})
}

type AlertingSetup struct {
	AlertingConfig `json:",inline"`
	// SkipDefaultAlerting if enable, the default config is not applied
	SkipDefaultAlerting bool `json:"skipDefaultAlerting"`
	// AlertOverrides allows overwriting alert labels
	// +optional
	AlertOverrides map[string]AlertingConfig `json:"alertOverrides,omitempty"`
}

type AlertingConfig struct {
	// RespCode the patrol resp code
	// +optional
	// +nullable
	// +kubebuilder:validation:Minimum:=1000
	// +kubebuilder:validation:Maximum:=9999
	RespCode *int `json:"respCode,omitempty"`
	// AlarmType the default alarm type
	// +optional
	AlarmType alerting.AlarmType `json:"alarmType"`
	// RespType alarm type for the default alerts
	// +optional
	RespType alerting.RespType `json:"respType"`
	// Severity the severity for the default alerts
	// +optional
	Severity alerting.Severity `json:"severity"`
	// Email email address used for alerts
	// +optional
	Email EMailType `json:"email"`
	// Incident if true, an incident is created
	// +optional
	// +nullable
	Incident *bool `json:"incident"`
}
