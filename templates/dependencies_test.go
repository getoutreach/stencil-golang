// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Template tests for the dependencies helper and module hooks that feed it.

package main_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/getoutreach/stencil/pkg/stenciltest"
	"gotest.tools/v3/assert"
)

// dependenciesOutput prints the result of the dependencies helper. It does not
// change module hooks, so it is safe to keep in the templates directory.
const dependenciesOutput = "testdata/dependencies/dependencies.txt.tpl"

// dependencyHooks adds dependencies through module hooks. The a.example/alpha
// entries check that v1.10.0 wins over v1.9.0, which needs a semantic version
// comparison. The stencil-golang/pkg entry checks that a hook cannot lower the
// version of a built-in dependency. The node entries with two versions check
// that a conflict is reported and that the first version is used.
const dependencyHooks = `{{- $_ := file.Skip "Test file" }}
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
  (dict "name" "@scope/alpha" "version" "^2.0.0")
  (dict "name" "@scope/alpha" "version" "^1.0.0")) }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules_dev" (list
  (dict "name" "zeta" "version" "^1.0.0")
  (dict "name" "alpha" "version" "^2.0.0")
  (dict "name" "alpha" "version" "^1.0.0")) }}
`

// conflictingNodeHooks adds two versions of the same node dependency.
const conflictingNodeHooks = `{{- $_ := file.Skip "Test file" }}
{{- $_ = stencil.AddToModuleHook "github.com/getoutreach/stencil-golang" "js_modules" (list
  (dict "name" "alpha" "version" "^1.0.0")
  (dict "name" "alpha" "version" "^2.0.0")) }}
`

// writeHookTemplate writes a template that changes module hooks to a temporary
// directory and returns its path. Stencil renders every template in the
// templates directory of a module, so a template that adds module hooks must
// not be kept there: a repository that uses this module would get its hooks.
func writeHookTemplate(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	assert.NilError(t, os.WriteFile(path, []byte(contents), 0o600))
	return path
}

func TestDependenciesFromModuleHooks(t *testing.T) {
	hooks := writeHookTemplate(t, "hooks.tpl", dependencyHooks)
	st := newStencilTest(t, dependenciesOutput, nil, hooks)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestDependabotWithModuleHooks(t *testing.T) {
	hooks := writeHookTemplate(t, "hooks.tpl", dependencyHooks)
	st := newStencilTest(t, ".github/dependabot.yml.tpl", nodeClientArgs, hooks)
	st.Run(stenciltest.RegenerateSnapshots())
}

// nodeClientArgs enable the generation of the Node.js gRPC client.
var nodeClientArgs = map[string]any{
	"service":           true,
	"serviceActivities": []any{"grpc"},
	"grpcClients":       []any{"node"},
}

func TestPackageHjsonConflictingNodeModuleHooks(t *testing.T) {
	hooks := writeHookTemplate(t, "hooks.tpl", conflictingNodeHooks)
	st := newStencilTest(t, "api/clients/node/package.hjson.tpl", nodeClientArgs, hooks)
	st.ErrorContains("conflicting versions")
	st.Run(false)
}

// A repository without the Node.js client does not write the versions, so it
// must not fail because of conflicting node dependencies. The snapshot only
// shows that the render succeeds, because stenciltest does not apply file.Skip.
func TestNoNodeClientIgnoresConflictingNodeModuleHooks(t *testing.T) {
	hooks := writeHookTemplate(t, "hooks.tpl", conflictingNodeHooks)
	st := newStencilTest(t, "api/clients/node/package.hjson.tpl", nil, hooks)
	st.Run(false)
}

// sideEffects matches the calls that change the output of other templates or
// fail the render.
var sideEffects = regexp.MustCompile(`AddToModuleHook|\bfail\b`)

// TestTestdataTemplatesHaveNoSideEffects fails if a template under testdata adds
// module hooks or fails the render. See writeHookTemplate for the reason.
func TestTestdataTemplatesHaveNoSideEffects(t *testing.T) {
	err := filepath.WalkDir("testdata", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".tpl" {
			return err
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		found := sideEffects.Find(contents)
		assert.Check(t, found == nil,
			"%s uses %q, write it to a temporary directory in the test instead", path, found)
		return nil
	})
	assert.NilError(t, err)
}
