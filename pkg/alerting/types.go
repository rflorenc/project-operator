//+kubebuilder:object:generate=true
package alerting

const (
	RespTypePhone = "PHONE"
	RespTypeSMS   = "SMS"
	RespTypeMail  = "MAIL"
)

// RespType Alerting response type
// +kubebuilder:validation:Enum=PHONE;SMS;MAIL
type RespType string

// Severity Alerting response type
// +kubebuilder:validation:critical;warning
type Severity string

// AlarmType alarm type
// +kubebuilder:validation:AUTO_OM;MANUAL
type AlarmType string
