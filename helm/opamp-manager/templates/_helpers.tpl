{{- define "opamp-manager.name" -}}
{{- .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "opamp-manager.fullname" -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "opamp-manager.labels" -}}
app.kubernetes.io/name: {{ include "opamp-manager.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "opamp-manager.selectorLabels" -}}
app.kubernetes.io/name: {{ include "opamp-manager.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
