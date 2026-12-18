package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestDowngrade(t *testing.T) {
	tests := []struct {
		name string
		err  interface {
			error
			Exit() int
		}
		sentinel error
		exit     int
		message  string
	}{
		{"distinct refusal", refusal.Downgrade{Installed: "2.0.0", Offered: "1.0.0"}, refusal.ErrDowngrade, refusal.ExitDowngrade, "1.0.0 is below installed 2.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.err, tt.sentinel)
			assert.Equal(t, tt.exit, tt.err.Exit())
			assert.Contains(t, tt.err.Error(), tt.message)
		})
	}
}
