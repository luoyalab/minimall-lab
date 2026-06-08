{{- define "minimall.labels" -}}
app.kubernetes.io/name: minimall
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{- end }}

{{- define "minimall.selectorLabels" -}}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "minimall.image" -}}
{{ .Values.image.repository }}:{{ required "image.tag must be set to an immutable release tag" .Values.image.tag }}
{{- end }}
