package workspace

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
		{name: "Folders", set: imports.Folders != nil},
		{name: "Spaces", set: imports.Spaces != nil},
		{name: "Threads", set: imports.Threads != nil},
		{name: "Operations", set: imports.Operations != nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, tt.set)
		})
	}
}
