{{- $_ := file.Skip "Test file" }}
{{- $deps := stencil.ApplyTemplate "dependencies" | fromYaml }}
go:
{{- range $name, $d := $deps.go }}
  {{ $name }} {{ $d.version }}
{{- end }}
nodejs dependencies:
{{- range $name, $d := $deps.nodejs.dependencies }}
  {{ $name }} {{ $d.version }}
{{- end }}
nodejs devDependencies:
{{- range $name, $d := $deps.nodejs.devDependencies }}
  {{ $name }} {{ $d.version }}
{{- end }}
conflicts:
{{- range $deps.conflicts }}
  {{ . }}
{{- end }}
