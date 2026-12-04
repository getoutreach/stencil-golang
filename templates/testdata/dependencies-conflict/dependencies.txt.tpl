{{- $_ := file.Skip "Test file" }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "go_modules" (list
  (dict "name" "a.example/alpha" "version" "v1.0.0")
  (dict "name" "a.example/alpha" "version" "v2.0.0")) }}
{{- $_ = stencil.ApplyTemplate "dependencies" }}
