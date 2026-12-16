package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
)

func TestSwitching(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(life *extensionlife.Extensionlife) error
		want []string
	}{
		{"enable", func(l *extensionlife.Extensionlife) error { return l.Enable(context.Background(), extensionID) }, []string{"cancel flow", "enable flow"}},
		{"disable", func(l *extensionlife.Extensionlife) error { return l.Disable(context.Background(), extensionID) }, []string{"disable flow"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newRig()
			require.NoError(t, tt.run(setup.life()))
			assert.Equal(t, tt.want, setup.journal.steps)

			failing := newRig()
			failing.power.fail = errBoom
			require.ErrorIs(t, tt.run(failing.life()), errBoom)
		})
	}
}

func TestRestartReachesTheExtension(t *testing.T) {
	t.Parallel()
	setup := newRig()

	setup.life().Restart(extensionID)

	assert.Equal(t, []string{"restart flow"}, setup.journal.steps)
}
