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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	// RequestStatusCreated created status
	RequestStatusCreated RequestStatus = "Created"
	// RequestStatusError error status
	RequestStatusError RequestStatus = "Error"
)

// RequestStatus status values of BITProjectRequest
// +kubebuilder:validation:Enum=Created;Error
type RequestStatus string

// BITProjectRequestSpec defines the desired state of BITProjectRequest
type BITProjectRequestSpec struct {
	// Classification classification is immutable in bit project
	Classification Classification `json:"classification"`
	// ContactEmails a list of contact emails
	ContactEmails EMailsType `json:"contactEmails"`

	// ServiceCode Project Service Code
	ServiceCode ServiceCodeType `json:"serviceCode"`

	Access   Access         `json:"access"`
	OrgGroup OrgGroupConfig `json:"orgGroup"`
}

// BITProjectRequestStatus defines the observed state of BITProjectRequest
type BITProjectRequestStatus struct {
	Status RequestStatus `json:"status"`
	// +optional
	Processed metav1.Time `json:"processed,omitempty"`
	// Errors of this request
	// +listType=set
	// +nullable
	Errors []string `json:"errors,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:resource:scope=Cluster,shortName=spr
//+kubebuilder:subresource:status
//+kubebuilder:printcolumn:name="Status",type=string,JSONPath=`.status.status`
//+kubebuilder:printcolumn:name="Processed",type=date,JSONPath=`.status.processed`
//+kubebuilder:printcolumn:name="Classification",type=string,JSONPath=`.spec.classification`
//+kubebuilder:printcolumn:name="OrgGroup",type=string,JSONPath=`.spec.orgGroup`

// BITProjectRequest is the Schema for the bitprojectrequests API
type BITProjectRequest struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BITProjectRequestSpec   `json:"spec,omitempty"`
	Status BITProjectRequestStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// BITProjectRequestList contains a list of BITProjectRequest
type BITProjectRequestList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BITProjectRequest `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BITProjectRequest{}, &BITProjectRequestList{})
}
