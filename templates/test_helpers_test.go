package main_test

import (
	"maps"
	"testing"

	"github.com/getoutreach/stencil-golang/internal/plugin"
	"github.com/getoutreach/stencil/pkg/stenciltest"
	"gotest.tools/v3/assert"
)

// stencilArgs provides base arguments which are merged with the
// provided extra stencil Arguments.
func stencilArgs(extraArgs map[string]any) map[string]any {
	args := map[string]any{
		"description":   "stenciled repo",
		"reportingTeam": "org-team",
	}

	maps.Copy(args, extraArgs)

	return args
}

// newStencilTest creates a new stencil test instance with the provided
// template filename and extra arguments merged with the base arguments. The
// extra templates are rendered with it, for example to add module hooks.
func newStencilTest(t *testing.T, templateFilename string, args map[string]any, extraTemplates ...string) *stenciltest.Template {
	t.Helper()
	st := stenciltest.New(t, templateFilename, append([]string{"_helpers.tpl"}, extraTemplates...)...)
	st.Args(stencilArgs(args))
	return st
}

// newStencilTestWithGolangPlugin creates a new stencil test instance with the
// stencil-golang plugin extension registered.
func newStencilTestWithGolangPlugin(t *testing.T, templateFilename string, args map[string]any) *stenciltest.Template {
	t.Helper()
	st := newStencilTest(t, templateFilename, args)

	p, err := plugin.NewStencilGolangPlugin(t.Context())
	assert.NilError(t, err)
	st.Ext("github.com/getoutreach/stencil-golang", p)

	return st
}

// assertTemplateSnapshot is a helper to validate a given template against a snapshot.
func assertTemplateSnapshot(t *testing.T, templateFilename string, args map[string]any) {
	t.Helper()
	st := newStencilTest(t, templateFilename, args)
	st.Run(stenciltest.RegenerateSnapshots())
}
