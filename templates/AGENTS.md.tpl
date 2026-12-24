{{- file.Skip "Virtual file for AGENTS.md module hooks from stencil-base" }}

{{- define "golangGenericCommands" }}

# golang
make gogenerate # Run go generate to create any generated code, such as protobufs or Kubernetes CRDs.
go mod tidy # Ensure your go.mod and go.sum files are up to date.
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsGenericCommands" (list (stencil.ApplyTemplate "golangGenericCommands")) }}

{{- define "golangDirectoryStructure" }}
  {{- if (stencil.Arg "service") }}
* `api/`: API definitions, such as protobuf files and OpenAPI specifications
* `bin/`: generated project executables.
* `cmd/`: main CLI Go code
* `deployments/`: Container publishing configuration
* `internal/`: internal (non-public) Go packages
* `testdata/`: test fixtures and other test data
  {{- end }}
* `scripts/`: internal development shell scripts _(**deprecated**, prefer to use `mise` tasks when appropriate)_
* `.vscode/`: VSCode configuration files
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsDirectoryStructure" (list (stencil.ApplyTemplate "golangDirectoryStructure")) }}

{{- define "golangReferences" }}
{{- /*
Disabled: agents would download the whole web page on every load, which is impractical.
| Idiomatic Go practices | Community-maintained checklist of common code review comments for Go. Fetch on every review and before generating Golang code. | [webpage](https://dmitri.shuralyov.com/idiomatic-go) |
| Effective Go | Official Go team guide to writing clear, idiomatic code. Fetch on every review and before generating Golang code. | [webpage](https://go.dev/doc/effective_go) |
*/ -}}
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsReferencesTable" (list (stencil.ApplyTemplate "golangReferences")) }}

{{- define "golangBoundariesAlways" }}
- Run `go mod tidy` after adding, removing or upgrading Go dependencies
- Run `make gogenerate` after modifying protobuf definitions or interfaces with generated code
- Match the error convention used by the service's handwritten Go code, including when adding a new package. If the service has no established convention, use the standard library `errors.New` and `fmt.Errorf("context: %w", err)`. If it uses `github.com/pkg/errors`, use its `errors.New`/`Wrap`/`Wrapf`. Never mix the two styles in one package. Always check errors with `errors.Is`/`errors.As`, never with type assertions like `err.(T)`.
{{- if eq (stencil.Arg "go.testLibraryPreference") "gotest.tools" }}
- Prefer `gotest.tools/v3/assert` in tests over `github.com/stretchr/testify` or hand-rolled assertions
{{- else }}
- Prefer `github.com/stretchr/testify` in tests over hand-rolled assertions
{{- end }}
- When a task touches `.go` files (PR review, writing code), read
  References table and fetch relevant references before you produce output,
  and name in the output which of its rules you applied or cleared.
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsBoundariesAlways" (list (stencil.ApplyTemplate "golangBoundariesAlways")) }}

{{- define "golangBoundariesAsk" }}
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsBoundariesAsk" (list (stencil.ApplyTemplate "golangBoundariesAsk")) }}

{{- define "golangBoundariesNever" }}
- Use `panic()` in production code paths
{{- end }}

{{ stencil.AddToModuleHook "github.com/getoutreach/stencil-base" "agentsBoundariesNever" (list (stencil.ApplyTemplate "golangBoundariesNever")) }}
