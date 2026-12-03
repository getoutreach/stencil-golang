# Linters

`stencil-golang` comes with a bunch of linters out of the box for each of the file formats that `stencil-golang` supports/uses.

A list of them is provided below. Note that the linters are defined in [devbase](https://github.com/getoutreach/devbase/blob/main/shell/validate.sh) and not actually in stencil-golang.

- Go: [golangci-lint](https://github.com/golangci/golangci-lint), [lintroller](https://github.com/getoutreach/lintroller)
- Bash: [shellcheck](https://github.com/koalaman/shellcheck)
- Terraform: [tflint](https://github.com/terraform-linters/tflint)

## goconst

The generated `scripts/golangci.yml` sets `exclude-types: [Call, CompositeLit]` for
[goconst](https://github.com/jgautheron/goconst). Since goconst 1.9.0 (shipped with
golangci-lint 2.12 and later), strings inside composite literals such as
`[]string{"https"}`, `map[string]string{"scheme": "https"}` or `T{Scheme: "https"}` are
counted as repeated strings. This flags trivial values that the Go standard library itself
repeats as raw strings. Excluding `CompositeLit` restores the detection scope of goconst 1.8.2
(golangci-lint 2.11 and earlier).

- `exclude-types` replaces golangci-lint's default (`["Call"]`), so `Call` must stay in the list.
- The values use the spelling from the golangci-lint JSON schema (`Call`, `CompositeLit`), so
  editors and `golangci-lint config verify` accept them. `golangci-lint run` also accepts them in
  lowercase.
- The option was added in golangci-lint 2.13, which is what devbase 2.41.0 and later pin.
  `golangci-lint run` ignores unknown settings, so older versions ignore `exclude-types` instead
  of failing. Only `golangci-lint config verify` flags it.
- golangci-lint 2.12 already counts composite literals but has no way to turn that off, so the
  option only takes effect from 2.13.
