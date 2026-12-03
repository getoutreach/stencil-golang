# Linters

`stencil-golang` comes with a bunch of linters out of the box for each of the file formats that `stencil-golang` supports/uses.

A list of them is provided below. Note that the linters are defined in [devbase](https://github.com/getoutreach/devbase/blob/main/shell/validate.sh) and not actually in stencil-golang.

- Go: [golangci-lint](https://github.com/golangci/golangci-lint), [lintroller](https://github.com/getoutreach/lintroller)
- Bash: [shellcheck](https://github.com/koalaman/shellcheck)
- Terraform: [tflint](https://github.com/terraform-linters/tflint)

## goconst

The generated `scripts/golangci.yml` sets `exclude-types: [call, compositelit]` for
[goconst](https://github.com/jgautheron/goconst). Since goconst 1.9.0 (shipped with
golangci-lint 2.12 and later), strings inside composite literals such as
`[]string{"https"}`, `map[string]string{"scheme": "https"}` or `T{Scheme: "https"}` are
counted as repeated strings. This flags trivial values that the Go standard library itself
repeats as raw strings. Excluding `compositelit` restores the detection scope of goconst 1.8.2
(golangci-lint 2.11 and earlier).

- `exclude-types` replaces golangci-lint's default (`["call"]`), so `call` must stay in the list.
- The option requires golangci-lint 2.13 or later, which is what devbase 2.41.0 and later pin.
  Older golangci-lint versions reject it, so upgrade devbase before upgrading stencil-golang.
