package bundle_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/stretchr/testify/require"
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

func TestFile_Reads(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "listed file", file: indexFile, want: "<html>1.0.0</html>"},
		{name: "component", file: wasmFile, want: "wasm-1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.File("demo", tt.file)

			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestFile_Refuses(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		id   domain.ExtensionID
		file string
		want error
	}{
		{name: "missing file", id: "demo", file: "tools/none.schema.json", want: model.ErrNotFound},
		{name: "parent segment", id: "demo", file: "../x", want: model.ErrInvalid},
		{name: "absolute", id: "demo", file: "/etc/passwd", want: model.ErrInvalid},
		{name: "unknown extension", id: "absent", file: indexFile, want: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := stage.File(tt.id, tt.file)

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")

	got, err := stage.Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), `"ID":"demo"`)
	_, err = stage.Manifest("absent")
	require.ErrorIs(t, err, model.ErrNotFound)
}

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
		require.Equal(t, []domain.ExtensionID{"demo"}, ids)
	})
}

func TestPinned(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)
	tests := []struct {
		name    string
		version string
		file    string
		want    string
		is      error
	}{
		{"reads a file of the pinned staged version", "2.0.0", wasmFile, "wasm-2.0.0", nil},
		{"reads a file of the current version", "1.0.0", wasmFile, "wasm-1.0.0", nil},
		{"refuses a path that climbs out", "2.0.0", "../x", "", model.ErrInvalid},
		{"reports a missing file", "2.0.0", "absent", "", model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.Pinned(tt.version).File("demo", tt.file)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestPinned_ManifestIsTheVersionsManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	got, err := stage.Pinned("2.0.0").Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), "2.0.0")
}
