{{/*
Expand the name of the chart.
*/}}
{{- define "project-operator.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Webhook service name
*/}}
{{- define "project-operator.webhookServiceName" -}}
{{ template "project-operator.name" . }}-webhook
{{- end }}

{{/*
Mail credentials secret name
*/}}
{{- define "project-operator.mailSecretName" -}}
{{ template "project-operator.name" . }}-mail-credentials
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "project-operator.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "project-operator.labels" -}}
helm.sh/chart: {{ include "project-operator.chart" . }}
{{ include "project-operator.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "project-operator.selectorLabels" -}}
app.kubernetes.io/name: {{ include "project-operator.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "project-operator.serviceAccountName" -}}
{{- include "project-operator.name" . }}
{{- end }}


{{/*
Create the name of the config configmap to use
*/}}
{{- define "project-operator.configName" -}}
{{- include "project-operator.name" . }}-config
{{- end }}

{{/*
Create the name of the ca bundle configmap to use
*/}}
{{- define "project-operator.caBundleName" -}}
{{- include "project-operator.name" . }}-ca-bundle
{{- end }}

{{/*
Create a map with all cluster role names to be needed to create cluster role bindings for the operator
A map is used to not have duplicated elements
*/}}
{{- define "project-operator.operatorClusterRoleNames" -}}
{{ printf "edit: true" }}
{{- range $roleName, $v  := .Values.config.clusterRoles.editRoles }}
{{ printf "%s: true" $roleName }}
{{- end }}
{{- range $roleName, $v  := .Values.config.clusterRoles.viewRoles }}
{{ printf "%s: true" $roleName }}
{{- end }}
{{- end }}

