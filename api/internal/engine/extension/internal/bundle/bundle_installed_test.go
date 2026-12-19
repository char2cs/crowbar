package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestInstalled(t *testing.T) {
	t.Run("missing home", func(t *testing.T) {
		stage := bundle.NewUnpacker(filepath.Join(t.TempDir(), "none"), fakeSpecs{}, &fakeCompiler{})

		ids, err := stage.Installed()

		require.NoError(t, err)
		require.Empty(t, ids)
	})
	t.Run("lists extensions with a current version", func(t *testing.T) {
		stage, home := newUnpacker(t, &fakeCompiler{})
		install(t, stage, "1.0.0")
		require.NoError(t, os.MkdirAll(filepath.Join(home, "stray"), 0o700))
		require.NoError(t, os.MkdirAll(filepath.Join(home, ".unpack-x"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(home, "file"), nil, 0o600))

		ids, err := stage.Installed()

		require.NoError(t, err)
		require.Equal(t, []extension.ID{"demo"}, ids)
	})
}
