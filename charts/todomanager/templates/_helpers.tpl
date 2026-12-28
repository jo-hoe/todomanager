{{/*
Expand the name of the chart.
*/}}
{{- define "todomanager.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
Truncated at 63 chars because some Kubernetes name fields are limited to this (DNS spec).
If the release name contains the chart name it is used as the full name.
*/}}
{{- define "todomanager.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "todomanager.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels applied to all resources.
*/}}
{{- define "todomanager.labels" -}}
helm.sh/chart: {{ include "todomanager.chart" . }}
{{ include "todomanager.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/component: cronjob
app.kubernetes.io/part-of: todomanager
{{- end }}

{{/*
Selector labels - used for pod selection and must remain stable across upgrades.
*/}}
{{- define "todomanager.selectorLabels" -}}
app.kubernetes.io/name: {{ include "todomanager.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the ServiceAccount to use.
*/}}
{{- define "todomanager.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "todomanager.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Resolve the name of the active backend's Secret.
Fails at render time if exactly one of create (with base64) or name is not set.

For todoist backend: uses todoist.secrets.{create,name,tokenBase64}
For mstodo backend:  uses mstodo.secrets.{create,name,credentialsBase64}
*/}}
{{- define "todomanager.secretName" -}}
{{- if eq .Values.backend "mstodo" }}
  {{- if and .Values.mstodo.secrets.create .Values.mstodo.secrets.name }}
    {{- fail "todomanager: set either mstodo.secrets.create or mstodo.secrets.name, not both" }}
  {{- else if .Values.mstodo.secrets.create }}
    {{- if not .Values.mstodo.secrets.credentialsBase64 }}
      {{- fail "todomanager: mstodo.secrets.credentialsBase64 is required when mstodo.secrets.create=true" }}
    {{- end }}
    {{- include "todomanager.fullname" . }}-mstodo-credentials
  {{- else if .Values.mstodo.secrets.name }}
    {{- .Values.mstodo.secrets.name }}
  {{- else }}
    {{- fail "todomanager: set either mstodo.secrets.create or mstodo.secrets.name for the mstodo backend" }}
  {{- end }}
{{- else }}
  {{- if and .Values.todoist.secrets.create .Values.todoist.secrets.name }}
    {{- fail "todomanager: set either todoist.secrets.create or todoist.secrets.name, not both" }}
  {{- else if .Values.todoist.secrets.create }}
    {{- if eq (.Values.todoist.authMode | default "token") "oauth" }}
      {{- if not .Values.todoist.secrets.credentialsBase64 }}
        {{- fail "todomanager: todoist.secrets.credentialsBase64 is required when create=true and authMode=oauth" }}
      {{- end }}
    {{- else }}
      {{- if not .Values.todoist.secrets.tokenBase64 }}
        {{- fail "todomanager: todoist.secrets.tokenBase64 is required when create=true and authMode=token" }}
      {{- end }}
    {{- end }}
    {{- include "todomanager.fullname" . }}-todoist-secret
  {{- else if .Values.todoist.secrets.name }}
    {{- .Values.todoist.secrets.name }}
  {{- else }}
    {{- fail "todomanager: set either todoist.secrets.create or todoist.secrets.name for the todoist backend" }}
  {{- end }}
{{- end }}
{{- end }}

{{/*
Compute the effective mount path for the todoist secret.
Defaults based on authMode: token -> /run/secrets/todoist, oauth -> /run/secrets/todoist-oauth.
*/}}
{{- define "todomanager.todoistMountPath" -}}
{{- if .Values.todoist.secrets.mountPath }}
{{- .Values.todoist.secrets.mountPath }}
{{- else if eq (.Values.todoist.authMode | default "token") "oauth" }}
/run/secrets/todoist-oauth
{{- else }}
/run/secrets/todoist
{{- end }}
{{- end }}
