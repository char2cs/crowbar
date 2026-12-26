package signal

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
		{name: "Events", set: imports.Events != nil},
		{name: "Decorations", set: imports.Decorations != nil},
		{name: "Constraints", set: imports.Constraints != nil},
		{name: "Calls", set: imports.Calls != nil},
		{name: "Interop", set: imports.Interop != nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, tt.set)
		})
	}
}
