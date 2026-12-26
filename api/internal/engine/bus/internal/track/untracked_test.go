package track_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/track"
)

func TestUntrackedAcceptsEveryCallWithoutEffect(t *testing.T) {
	delivery := track.Untracked()
	require.NotPanics(t, func() {
		delivery.Submit("space", 1)
		delivery.Settle(context.Background(), "space", 1)
		delivery.Skip(context.Background(), "space", 2)
	})
}
