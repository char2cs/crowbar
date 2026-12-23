package overlay_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/overlay"
)

func TestListsMergeHeldKeysWithStoredOnesUnderAPrefix(t *testing.T) {
	ctx := context.Background()
	ports := overlay.New(owner, newBase().ports()).Ports()
	_, err := ports.Writes.Set(ctx, owner, "key/new", []byte("v"), nil)
	require.NoError(t, err)
	_, err = ports.Writes.Set(ctx, owner, "other", []byte("v"), nil)
	require.NoError(t, err)

	keys, err := ports.Entries.List(ctx, owner, "k")

	require.NoError(t, err)
	require.Equal(t, []string{"kept", "key/new"}, keys)
}
