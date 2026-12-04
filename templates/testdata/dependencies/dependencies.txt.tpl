{{- $_ := file.Skip "Test file" }}
{{- /* The hook entries are out of alphabetical order on purpose. */}}
{{- /* A repeated entry with the same version is allowed. */}}
{{- /* An entry named like a built-in dependency replaces it. */}}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "go_modules" (list
  (dict "name" "z.example/zed" "version" "v1.0.0")
  (dict "name" "a.example/alpha" "version" "v2.0.0")
  (dict "name" "github.com/getoutreach/gobox" "version" "v9.9.9")
  (dict "name" "a.example/alpha" "version" "v2.0.0")) }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules" (list
  (dict "name" "@scope/zed" "version" "^1.0.0")
  (dict "name" "@scope/alpha" "version" "^2.0.0")) }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules_dev" (list
  (dict "name" "zeta" "version" "^1.0.0")
  (dict "name" "alpha" "version" "^2.0.0")) }}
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
