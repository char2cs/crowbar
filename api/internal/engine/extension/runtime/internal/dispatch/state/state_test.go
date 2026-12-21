package state

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFill(t *testing.T) {
	var imports wit.Imports

	Fill(&imports, nil)

	tests := []struct {
		name string
		set  bool
	}{
		{name: "Storage", set: imports.Storage != nil},
		{name: "Settings", set: imports.Settings != nil},
		{name: "Migration", set: imports.Migration != nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, tt.set)
		})
	}
}
