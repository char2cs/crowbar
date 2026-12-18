package bundle_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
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
	require.ErrorIs(t, stage.Rollback("demo"), fault.ErrNotFound)

	_, err = stage.Install(ctx, write(t, good("3.0.0").build(t)))
	require.NoError(t, err)
	require.NoError(t, stage.Settle("demo"))
	require.NoDirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.DirExists(t, filepath.Join(home, "demo", "3.0.0"))
	require.ErrorIs(t, stage.Rollback("demo"), fault.ErrNotFound)
}

func TestVersions_UnknownExtension(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})

	_, err := stage.Current("absent")

	require.ErrorIs(t, err, fault.ErrNotFound)
	require.ErrorIs(t, stage.Rollback("absent"), fault.ErrNotFound)
	require.ErrorIs(t, stage.Settle("absent"), fault.ErrNotFound)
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
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestVersions_ActivateMovesThePointerAndKeepsThePrevious(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	require.NoError(t, stage.Activate("demo", "2.0.0"))

	require.Equal(t, "2.0.0", current(t, stage))
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.NoError(t, stage.Rollback("demo"))
	require.Equal(t, "1.0.0", current(t, stage))
}

func TestVersions_Discard(t *testing.T) {
	tests := []struct {
		name    string
		version string
		check   func(t require.TestingT, path string, msgAndArgs ...any)
	}{
		{"removes a staged version nothing points to", "2.0.0", require.NoDirExists},
		{"keeps the version the pointer names", "1.0.0", require.DirExists},
		{"ignores a version that is absent", "9.0.0", require.NoDirExists},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage, home := newUnpacker(t, &fakeCompiler{})
			install(t, stage, "1.0.0")
			_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
			require.NoError(t, err)

			require.NoError(t, stage.Discard("demo", tt.version))

			tt.check(t, filepath.Join(home, "demo", tt.version))
		})
	}
}
