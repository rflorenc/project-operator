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
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BITProjectConfigurationSpec defines the desired state of BITProjectConfiguration
type BITProjectConfigurationSpec struct {
	// ClusterRoles the cluster roles for this project
	ClusterRoles ClusterRoles `json:"ClusterRoles"`
	// NodeSelector Project Node Selector
	NodeSelector map[string]string `json:"nodeSelector"`

	Resources BITProjectConfigurationSpecResources `json:"resources"`

	// AdditionalPolicyRules
	AdditionalPolicyRules map[string]rbacv1.PolicyRule `json:"additionalPolicyRules"`
}

// BITProjectConfigurationStatus defines the observed state of BITProjectConfiguration
type BITProjectConfigurationStatus struct {
}

//+kubebuilder:object:root=true
//+kubebuilder:resource:scope=Cluster,shortName=spc
//+kubebuilder:subresource:status

// BITProjectConfiguration is the Schema for the bitprojectconfigurations API
type BITProjectConfiguration struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BITProjectConfigurationSpec   `json:"spec,omitempty"`
	Status BITProjectConfigurationStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// BITProjectConfigurationList contains a list of BITProjectConfiguration
type BITProjectConfigurationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BITProjectConfiguration `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BITProjectConfiguration{}, &BITProjectConfigurationList{})
}
