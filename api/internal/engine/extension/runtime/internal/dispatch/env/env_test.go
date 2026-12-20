package env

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
		{name: "WallClock", set: imports.WallClock != nil},
		{name: "Random", set: imports.Random != nil},
		{name: "Log", set: imports.Log != nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, tt.set)
		})
	}
}
