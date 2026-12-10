{{- file.Skip "Exposes template functions" }}

{{- if and (not (stencil.Arg "service")) (not (empty (stencil.Arg "serviceActivities"))) }}
{{ fail "service has to be set to \"true\" in order to supply \"serviceActivities\"" }}
{{- end }}

# This will be better when we rollout the versions functionality
# in stencil later.
{{- define "goVersion" }}
{{- stencil.Arg "versions.go" -}}
{{- end }}

{{- define "toolVersions" }}
- name: golang
  version: {{ stencil.ApplyTemplate "goVersion" | trim | squote }}
# Used in CI
- name: protoc
  version: 21.5
{{- if has "ruby" (stencil.Arg "grpcClients") }}
- name: ruby
  version: {{ stencil.Arg "versions.grpcClients.ruby" }}
{{- end }}
{{- end }}

# Determines the CGO_ENABLED value
{{- define "cgoEnabled" -}}
{{- if stencil.Arg "enableCgo" -}}
1
{{- else -}}
0
{{- end -}}
{{- end }}

# Registers our versions w/ stencil-base
{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "toolVersions" (stencil.ApplyTemplate "toolVersions" | fromYaml) }}

# Returns the currentYear in UTC
{{- define "currentYear" }}
{{- dateInZone "2006" (now) "UTC" }}
{{- end }}

# Returns a underscored version of the application's name
# that's safe to be used in packages
{{- define "goPackageSafeName" }}
{{- regexReplaceAll "\\W+" .Config.Name "_"  }}
{{- end }}

# Return a title cased name from repo name
# that's safe to be used in GRPC codes
{{- define "goTitleCaseName" }}
{{- .Config.Name | replace "_" "-" | title | replace "-" "" -}}
{{- end }}

# Returns "true" if the gRPC client for the given language should be generated,
# and nothing otherwise. A template that skips its file still runs to the end,
# so use this to guard work that must only happen when the file is generated.
{{- define "grpcClientEnabled" }}
{{- $grpcClient := . }}
{{- $serviceActivities := (stencil.Arg "serviceActivities") }}
{{- $grpcClients := (stencil.Arg "grpcClients") }}
{{- if and (or (not (stencil.Arg "service")) (has "grpc" $serviceActivities)) (has $grpcClient $grpcClients) }}
{{- print "true" }}
{{- end }}
{{- end }}

# Skips the current file if a Node.js gRPC client shouldn't be generated
# {{- $_ := stencil.ApplyTemplate "skipGrpcClient" "node" -}}
{{- define "skipGrpcClient" }}
{{- if not (stencil.ApplyTemplate "grpcClientEnabled" .) }}
  {{ $_ := file.Skip (printf "Not a gRPC service/library, or %s client not specified in grpcClients" .) }}
{{- end }}
{{- end }}

{{- /* skipIfNotService skips the current file if we're not a service */}}
{{- define "skipIfNotService" }}
{{- if not (stencil.Arg "service") }}
  {{ file.Skip "Not a service" }}
{{- end }}
{{- end }}

{{- /* skipUnlessBuildContainer skips the current file if we're not building a container image, either for a service or the default CLI. */}}
{{- define "skipUnlessBuildContainer" }}
{{- if not (or (stencil.Arg "service") (and (stencil.Arg "commands") (stencil.Arg "deployment.buildContainerForCLI"))) }}
  {{ file.Skip "Not building a container image" }}
{{- end }}
{{- end }}


# Returns the copyright string
{{- define "copyright" }}
{{- if stencil.Arg "oss" }}
{{- printf "Copyright %s Outreach Corporation. Licensed under the Apache License 2.0." (stencil.ApplyTemplate "currentYear") }}
{{- else }}
{{- printf "Copyright %s Outreach Corporation. All Rights Reserved." (stencil.ApplyTemplate "currentYear") }}
{{- end }}
{{- end }}

# Returns the import path for this application.
{{- define "appImportPath" }}
{{- list "github.com" .Runtime.Box.Org .Config.Name | join "/" }}
{{- end }}

# Returns the major version of github.com/getoutreach/httpx to use: "v1" if
# the existing go.mod directly requires httpx v1 but not httpx/v2, "v2"
# otherwise, including for new repositories.
{{- define "httpxMajorVersion" }}
{{- $version := "v2" }}
{{- if stencil.Exists "go.mod" }}
{{- $goMod := stencil.ReadFile "go.mod" }}
{{- $requiresV1 := extensions.Call "github.com/getoutreach/stencil-golang.GoModRequiresDirectly" "go.mod" $goMod "github.com/getoutreach/httpx" }}
{{- $requiresV2 := extensions.Call "github.com/getoutreach/stencil-golang.GoModRequiresDirectly" "go.mod" $goMod "github.com/getoutreach/httpx/v2" }}
{{- if and $requiresV1 (not $requiresV2) }}
{{- $version = "v1" }}
{{- end }}
{{- end }}
{{- $version }}
{{- end }}

# Returns the module path of the httpx major version to use.
{{- define "httpxModule" }}
{{- if eq (stencil.ApplyTemplate "httpxMajorVersion") "v1" }}
{{- print "github.com/getoutreach/httpx" }}
{{- else }}
{{- print "github.com/getoutreach/httpx/v2" }}
{{- end }}
{{- end }}

# Service names may have hyphens in them, but Golang structs and Protobuf
# services may NOT have hyphens in their name. To keep generated code valid,
# convert the service name 'example-service' into 'ExampleService' for
# compatibility.
{{- define "serviceNameLanguageSafe" }}
{{- regexReplaceAllLiteral "\\W+" .Config.Name " " | title | replace " " "" }}
{{- end }}


# Add requested required dependencies that weren't already programmatically added by
# another stencil module (to the devenv.dependencies.required module hook).
{{- range (stencil.Arg "dependencies.required") }}
	{{- if not (has . (stencil.GetModuleHook "devenv.dependencies.required")) }}
		{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "devenv.dependencies.required" (list .) }}
	{{- end }}
{{- end }}

# Add requested optional dependencies that weren't already programmatically added by
# another stencil module (to the devenv.dependencies.optional module hook).
{{- range (stencil.Arg "dependencies.optional") }}
	{{- if not (has . (stencil.GetModuleHook "devenv.dependencies.optional")) }}
		{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "devenv.dependencies.optional" (list .) }}
	{{- end }}
{{- end }}

{{- define "vaultSecrets" }}
secrets:
{{- range $secret := stencil.Arg "vaultSecrets"}}
- "{{ $secret }}"
{{- end }}
{{- range $secret := stencil.GetModuleHook "injectedVaultSecrets" }}
- "{{ $secret }}"
{{- end }}
{{- end }}

# Adds the entries of a module hook to the "into" map of dependencies keyed by
# name. Entries with the same name and different versions are resolved the same
# way in every run, whatever the order of the modules. If "highest" is set, the
# highest semantic version wins, including the version of a built-in dependency
# with the same name, so a hook cannot lower it. Versions that are equal as
# semantic versions, such as v2.0.0 and v2.0.0+incompatible, resolve to the first
# one in alphabetical order. Otherwise an entry replaces a built-in dependency
# with the same name. Version ranges cannot be ordered, so if the entries of the
# hook disagree, the first version in alphabetical order is used and a message
# is added to the "conflicts" map for the templates that use the version.
{{- define "addDependencyHook" }}
{{- $_ := "" }}
{{- $versions := dict }}
{{- if $.highest }}
{{- range $name, $d := $.into }}
{{- $_ = set $versions $name (list (toString $d.version)) }}
{{- end }}
{{- end }}
{{- range stencil.GetModuleHook .hook }}
{{- $known := get $versions .name | default (list) }}
{{- if not (has (toString .version) $known) }}
{{- $_ = set $versions .name (append $known (toString .version)) }}
{{- end }}
{{- end }}
{{- range $name, $known := $versions }}
{{- $sorted := sortAlpha $known }}
{{- $version := index $sorted 0 }}
{{- if gt (len $sorted) 1 }}
{{- if $.highest }}
{{- range $sorted }}
{{- if gt ((semver .).Compare (semver $version)) 0 }}
{{- $version = . }}
{{- end }}
{{- end }}
{{- else }}
{{- $_ = set $.conflicts (printf "module hook %q has conflicting versions for %q: %s" $.hook $name (join ", " $sorted)) true }}
{{- end }}
{{- end }}
{{- $_ = set $.into $name (dict "version" $version) }}
{{- end }}
{{- end }}

# Dependencies for the service. Entries are keyed by name, so ranging over them
# gives a sorted and deterministic order. The "conflicts" list describes node
# dependencies that module hooks request with different versions. Only a
# template that writes those versions needs to fail when the list is not empty.
{{- define "dependencies" }}
{{- $deps := stencil.ApplyTemplate "staticDependencies" | fromYaml }}
{{- $conflicts := dict }}
{{- $_ := stencil.ApplyTemplate "addDependencyHook" (dict "hook" "go_modules" "into" $deps.go "highest" true) }}
{{- $_ = stencil.ApplyTemplate "addDependencyHook" (dict "hook" "js_modules" "into" $deps.nodejs.dependencies "conflicts" $conflicts) }}
{{- $_ = stencil.ApplyTemplate "addDependencyHook" (dict "hook" "js_modules_dev" "into" $deps.nodejs.devDependencies "conflicts" $conflicts) }}
{{- $_ = set $deps "conflicts" (keys $conflicts | sortAlpha) }}
{{- toYaml $deps }}
{{- end }}

# Dependencies that stencil-golang always adds, before module hooks are applied.
{{- define "staticDependencies" }}
go:
  github.com/getoutreach/gobox:
    version: v1.120.1
  github.com/getoutreach/stencil-golang/pkg:
    # To obtain, set `github.com/getoutreach/stencil-golang/pkg` to 'main'
    # in a go.mod and run `go mod tidy`.
    version: v0.0.0-20261006153409-014647f9a514

{{- if has "grpc" (stencil.Arg "serviceActivities") }}
  google.golang.org/grpc:
    version: v1.37.0
  github.com/getoutreach/orgservice:
    version: v1.148.6
    # Used for grpcx
  github.com/getoutreach/services:
    version: v1.218.0
{{- end }}
{{- if has "http" (stencil.Arg "serviceActivities") }}
{{- if eq (stencil.ApplyTemplate "httpxMajorVersion") "v1" }}
  github.com/getoutreach/httpx:
    version: v1.17.7
{{- else }}
  github.com/getoutreach/httpx/v2:
    version: v2.0.5
{{- end }}
{{- end }}

{{- if stencil.Arg "commands" }}
{{- if eq (stencil.Arg "versions.urfave-cli") "v3" }}
  github.com/urfave/cli/v3:
    version: v3.3.3
{{- else }}
  github.com/urfave/cli/v2:
    version: v2.16.3
{{- end }}
{{- end }}

{{- if stencil.Arg "kubernetes.groups" }}
  github.com/getoutreach/k8slib:
    version: v1.0.0
  k8s.io/apimachinery:
    version: v0.31.3
  k8s.io/client-go:
    version: v0.31.0
  sigs.k8s.io/controller-runtime:
    version: v0.19.0
{{- end }}

nodejs:
  dependencies:
    "@grpc/grpc-js":
      # This version should be synced with the same dependency in @getoutreach/grpc-client
      version: "1.8.22"
    "@getoutreach/grpc-client":
      version: ^2.4.0
    "@getoutreach/find":
      version: ^1.1.0
    "@types/google-protobuf":
      version: ^3.15.0
    google-protobuf:
      version: ^3.15.0
    ts-enum-util:
      version: ^4.0.2
    winston:
      version: ^3.13.0
  devDependencies:
    "@getoutreach/oxlint-config":
      version: ^1.0.0
    "@types/jest":
      version: ^26.0.15
    "@types/node":
      version: ^22.18.3
    grpc-tools:
      version: ^1.12.4
    grpc_tools_node_protoc_ts:
      version: ^5.0.1
    jest:
      version: ^26.6.3
    npm-run-all:
      version: ^4.1.5
    oxlint:
      version: ^1.58.0
    prettier:
      version: ^3.0.0
    ts-jest:
      version: ^26.4.4
    ts-node:
      version: ^9.0.0
    tsconfig-paths:
      version: ^3.9.0
    typescript:
      version: ^4.9.5
  yarnResolutions:
    grpc_tools_node_protoc_ts/handlebars:
      version: ^4.7.9
{{- end }}
