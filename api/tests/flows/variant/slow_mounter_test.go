package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestSlowMounterPreparesTheBackingDirectoryAndPropagatesCancellation(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "flow-1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := variant.NewSlowMounter(slowfs.Delay(0)).Mount(ctx, dir)
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, variant.ErrSkipped)
	info, statErr := os.Stat(dir + ".backing")
	require.NoError(t, statErr)
	require.True(t, info.IsDir())
}

func TestSlowMounterFailsWhenTheBackingDirectoryCannotBeMade(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	_, err := variant.NewSlowMounter(slowfs.Delay(0)).Mount(context.Background(), filepath.Join(blocker, "flow"))
	require.Error(t, err)
}
