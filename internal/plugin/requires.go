// Copyright 2026 Outreach Corporation. All Rights Reserved.

// Description: Provides tools for inspecting the requirements of a go.mod file.

package plugin

import (
	"fmt"

	"github.com/getoutreach/stencil/pkg/extensions/apiv1"
	"golang.org/x/mod/modfile"
)

// GoModRequiresDirectly reports whether a go.mod file directly requires
// a module. Requirements marked as "// indirect" are ignored.
//
// Arguments: go.mod file name, go.mod contents, module path.
func GoModRequiresDirectly(t *apiv1.TemplateFunctionExec) (bool, error) {
	fileName, ok := t.Arguments[0].(string)
	if !ok {
		return false, fmt.Errorf("%w: expected go.mod file name to be of type string, got %T", ErrInvalidArgumentType, t.Arguments[0])
	}

	contents, ok := t.Arguments[1].(string)
	if !ok {
		return false, fmt.Errorf("%w: expected go.mod file to be of type string, got %T", ErrInvalidArgumentType, t.Arguments[1])
	}

	modulePath, ok := t.Arguments[2].(string)
	if !ok {
		return false, fmt.Errorf("%w: expected module path to be of type string, got %T", ErrInvalidArgumentType, t.Arguments[2])
	}

	mod, err := modfile.Parse(fileName, []byte(contents), nil)
	if err != nil {
		return false, fmt.Errorf("failed to parse %s: %w", fileName, err)
	}

	for _, req := range mod.Require {
		if req.Mod.Path == modulePath && !req.Indirect {
			return true, nil
		}
	}

	return false, nil
}
