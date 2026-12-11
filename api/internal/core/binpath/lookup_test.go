package binpath_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ port.BinPath = binpath.NewLookup()

func TestLookup_Resolve(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"unknown name returned unchanged", "crowbar-no-such-binary", "crowbar-no-such-binary"},
		{"matches the package function", "sh", binpath.Resolve("sh")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, binpath.NewLookup().Resolve(tc.input))
		})
	}
}
