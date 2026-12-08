{{- $_ := file.Skip "Test file" }}
{{- /* v1.10.0 must win over v1.9.0, which it does only if versions are compared as semantic versions and not as text. A hook must not lower the version of a built-in dependency, such as the stencil-golang/pkg entry below. */}}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "go_modules" (list
  (dict "name" "z.example/zed" "version" "v1.0.0")
  (dict "name" "a.example/alpha" "version" "v1.9.0")
  (dict "name" "github.com/getoutreach/gobox" "version" "v9.9.9")
  (dict "name" "a.example/alpha" "version" "v1.10.0")
  (dict "name" "a.example/alpha" "version" "v1.9.0")
  (dict "name" "b.example/beta" "version" "v2.0.0+incompatible")
  (dict "name" "b.example/beta" "version" "v2.0.0")
  (dict "name" "github.com/getoutreach/stencil-golang/pkg" "version" "v0.0.0-20200101000000-000000000000")) }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules" (list
  (dict "name" "@scope/zed" "version" "^1.0.0")
  (dict "name" "@scope/alpha" "version" "^2.0.0")) }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules_dev" (list
  (dict "name" "zeta" "version" "^1.0.0")
  (dict "name" "alpha" "version" "^2.0.0")) }}
