// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Template tests for the dependencies helper and module hooks that feed it.

package main_test

import (
	"testing"

	"github.com/getoutreach/stencil/pkg/stenciltest"
)

// dependencyHooks is the template that adds dependencies through module hooks.
const dependencyHooks = "testdata/dependencies/hooks.tpl"

func TestDependenciesFromModuleHooks(t *testing.T) {
	st := newStencilTest(t, "testdata/dependencies/dependencies.txt.tpl", nil, dependencyHooks)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestDependabotWithModuleHooks(t *testing.T) {
	st := newStencilTest(t, ".github/dependabot.yml.tpl", map[string]any{
		"service":           true,
		"serviceActivities": []any{"grpc"},
		"grpcClients":       []any{"node"},
	}, dependencyHooks)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestDependenciesConflictingNodeModuleHooks(t *testing.T) {
	st := newStencilTest(t, "testdata/dependencies-conflict/dependencies.txt.tpl", nil)
	st.ErrorContains("conflicting versions")
	st.Run(false)
}
