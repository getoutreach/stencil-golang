{{- $_ := file.Skip "Test file" }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules" (list
  (dict "name" "alpha" "version" "^1.0.0")
  (dict "name" "alpha" "version" "^2.0.0")) }}
{{- $_ = stencil.ApplyTemplate "dependencies" }}
