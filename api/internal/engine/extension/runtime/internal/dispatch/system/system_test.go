package system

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
		{name: "Fs", set: imports.Fs != nil},
		{name: "Process", set: imports.Process != nil},
		{name: "Net", set: imports.Net != nil},
		{name: "Secret", set: imports.Secret != nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, tt.set)
		})
	}
}
