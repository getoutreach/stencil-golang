// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Template tests for the dependencies helper and module hooks that feed it.

package main_test

import (
	"testing"
)

func TestDependenciesFromModuleHooks(t *testing.T) {
	assertTemplateSnapshot(t, "testdata/dependencies/dependencies.txt.tpl", nil)
}

func TestDependenciesConflictingModuleHooks(t *testing.T) {
	st := newStencilTest(t, "testdata/dependencies-conflict/dependencies.txt.tpl", nil)
	st.ErrorContains("conflicting versions")
	st.Run(false)
}
