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
Resolve the name of the Secret holding the Todoist token.
Fails at render time if neither existingSecret nor token is provided.
*/}}
{{- define "todomanager.secretName" -}}
{{- if and .Values.todoist.existingSecret .Values.todoist.token }}
{{- fail "todomanager: set either todoist.existingSecret or todoist.token, not both" }}
{{- else if .Values.todoist.existingSecret }}
{{- .Values.todoist.existingSecret }}
{{- else if .Values.todoist.token }}
{{- include "todomanager.fullname" . }}-token
{{- else }}
{{- fail "todomanager: either todoist.existingSecret or todoist.token must be set" }}
{{- end }}
{{- end }}
