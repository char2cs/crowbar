package bundle_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestVersions_UpdateRollbackSettle(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, write(t, good("1.0.0").build(t)))
	require.NoError(t, err)
	_, err = stage.Install(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	current, err := stage.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "2.0.0", current)
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))

	require.NoError(t, stage.Rollback("demo"))
	current, err = stage.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "1.0.0", current)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
	require.ErrorIs(t, stage.Rollback("demo"), model.ErrNotFound)

	_, err = stage.Install(ctx, write(t, good("3.0.0").build(t)))
	require.NoError(t, err)
	require.NoError(t, stage.Settle("demo"))
	require.NoDirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.DirExists(t, filepath.Join(home, "demo", "3.0.0"))
	require.ErrorIs(t, stage.Rollback("demo"), model.ErrNotFound)
}

func TestVersions_UnknownExtension(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})

	_, err := stage.Current("absent")

	require.ErrorIs(t, err, model.ErrNotFound)
	require.ErrorIs(t, stage.Rollback("absent"), model.ErrNotFound)
	require.ErrorIs(t, stage.Settle("absent"), model.ErrNotFound)
}

func TestVersions_RemoveDeletesEveryVersion(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, write(t, good("1.0.0").build(t)))
	require.NoError(t, err)
	_, err = stage.Install(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	require.NoError(t, stage.Remove("demo"))

	require.NoDirExists(t, filepath.Join(home, "demo"))
	_, err = stage.Current("demo")
	require.ErrorIs(t, err, model.ErrNotFound)
}
