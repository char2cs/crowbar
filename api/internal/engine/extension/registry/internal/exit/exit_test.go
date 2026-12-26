package exit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/exit"
)

func TestExitOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    int
	}{
		{"bad package", "bad package: files: sha256 differs from files", 10},
		{"over the size limit", "bad package: package: larger than 33554432 bytes", 10},
		{"reserved id from the record", "id is reserved: git", 11},
		{"reserved id from the unpacker", "bad package: id: id is reserved for the extension bundled in the Engine: git", 11},
		{"downgrade", "downgrade refused: 1.0.0 is below installed 2.0.0", 12},
		{"needs a newer crowbar", "needs a newer Crowbar: demo", 13},
		{"still on", "Turn it off in Crowbar first: demo", 15},
		{"bundled", "bundled extensions can be turned off, not uninstalled: git", 16},
		{"different digest", "a different package with this version is installed: 1.0.0", 18},
		{"anything else", "disk is full", 1},
		{"empty", "", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, exit.Of(tc.message))
		})
	}
}
