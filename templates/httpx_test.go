// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Template tests for choosing the httpx major version.

package main_test

import (
	"os"
	"testing"

	"github.com/getoutreach/stencil/pkg/stenciltest"
	"gotest.tools/v3/assert"
)

// useGoMod copies a go.mod fixture from testdata/httpx to go.mod in the
// current working directory, where stencil reads the existing go.mod from,
// and removes it when the test ends. Call it after creating the stencil test,
// which looks for the module root by searching for a go.mod file.
func useGoMod(t *testing.T, fixture string) {
	t.Helper()
	contents, err := os.ReadFile("testdata/httpx/" + fixture)
	assert.NilError(t, err)
	assert.NilError(t, os.WriteFile("go.mod", contents, 0o600))
	t.Cleanup(func() { os.Remove("go.mod") })
}

var httpServiceArgs = map[string]any{
	"service":           true,
	"serviceActivities": []any{"http"},
}

func TestHTTPServiceHttpxNewRepo(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/httpservice.go.tpl", httpServiceArgs)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestHTTPServiceHttpxV1(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/httpservice.go.tpl", httpServiceArgs)
	useGoMod(t, "v1.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestHTTPServiceHttpxV2(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/httpservice.go.tpl", httpServiceArgs)
	useGoMod(t, "v2.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestHTTPServiceHttpxV1AndV2(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/httpservice.go.tpl", httpServiceArgs)
	useGoMod(t, "v1-and-v2.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestHTTPHandlerHttpxV1(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/handler.go.tpl", httpServiceArgs)
	useGoMod(t, "v1.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestHTTPHandlerHttpxNewRepo(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "internal/appName/http/handler.go.tpl", httpServiceArgs)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestGoModHttpxNewRepo(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", httpServiceArgs)
	st.Run(stenciltest.RegenerateSnapshots())
}

// The generated go.mod must not add httpx v1 back to a repository that uses v2.
func TestGoModHttpxV2(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", httpServiceArgs)
	useGoMod(t, "v2.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}

// The generated go.mod must not add httpx v2 to a repository that uses v1.
func TestGoModHttpxV1(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", httpServiceArgs)
	useGoMod(t, "v1.go.mod")
	st.Run(stenciltest.RegenerateSnapshots())
}
