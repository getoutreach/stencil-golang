// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Tests for inspecting the requirements of a go.mod file.

package plugin

import (
	"testing"

	"github.com/getoutreach/stencil/pkg/extensions/apiv1"
	"gotest.tools/v3/assert"
)

const requiresGoMod = `module github.com/getoutreach/example

go 1.25

require (
	github.com/getoutreach/direct v1.0.0
	github.com/getoutreach/indirect v1.0.0 // indirect
)

replace github.com/getoutreach/replaced => ../replaced
`

func TestGoModRequiresDirectly(t *testing.T) {
	tests := []struct {
		name       string
		modulePath string
		want       bool
	}{
		{name: "direct requirement", modulePath: "github.com/getoutreach/direct", want: true},
		{name: "indirect requirement", modulePath: "github.com/getoutreach/indirect", want: false},
		{name: "replacement only", modulePath: "github.com/getoutreach/replaced", want: false},
		{name: "missing", modulePath: "github.com/getoutreach/missing", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GoModRequiresDirectly(&apiv1.TemplateFunctionExec{
				Name:      "GoModRequiresDirectly",
				Arguments: []any{"go.mod", requiresGoMod, tt.modulePath},
			})
			assert.NilError(t, err)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestGoModRequiresDirectlyInvalidGoMod(t *testing.T) {
	_, err := GoModRequiresDirectly(&apiv1.TemplateFunctionExec{
		Name:      "GoModRequiresDirectly",
		Arguments: []any{"go.mod", "not a go.mod", "github.com/getoutreach/direct"},
	})
	assert.ErrorContains(t, err, "failed to parse go.mod")
}

func TestGoModRequiresDirectlyInvalidArgument(t *testing.T) {
	_, err := GoModRequiresDirectly(&apiv1.TemplateFunctionExec{
		Name:      "GoModRequiresDirectly",
		Arguments: []any{"go.mod", requiresGoMod, 1},
	})
	assert.ErrorIs(t, err, ErrInvalidArgumentType)
}
