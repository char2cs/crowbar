package stage_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"

	"github.com/stretchr/testify/require"
)

func requireKept(
	t *testing.T,
	dir string,
	name string,
	want string,
) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, name))
	require.NoError(t, err)
	require.Equal(t, want, string(body))
}

func TestArtifactsKeep(t *testing.T) {
	artifacts := stage.Artifacts{Dir: filepath.Join(t.TempDir(), "out")}
	require.NoError(t, artifacts.Keep("stream.ndjson", strings.NewReader("frames")))
	requireKept(t, artifacts.Dir, "stream.ndjson", "frames")
	require.NoError(t, artifacts.Keep("stream.ndjson", strings.NewReader("again")))
	requireKept(t, artifacts.Dir, "stream.ndjson", "again")
}

func TestArtifactsKeepRejectsNames(t *testing.T) {
	for _, name := range []string{"a/b.log", "../b.log", ""} {
		artifacts := stage.Artifacts{Dir: t.TempDir()}
		err := artifacts.Keep(name, strings.NewReader("frames"))
		require.ErrorIs(t, err, stage.ErrArtifactName, name)
	}
}

func TestArtifactsKeepFile(t *testing.T) {
	source := filepath.Join(t.TempDir(), "shot.png")
	require.NoError(t, os.WriteFile(source, []byte("png"), 0o600))
	artifacts := stage.Artifacts{Dir: t.TempDir()}

	require.NoError(t, artifacts.KeepFile("screenshot.png", source))
	requireKept(t, artifacts.Dir, "screenshot.png", "png")

	require.ErrorIs(t, artifacts.KeepFile("x", filepath.Join(t.TempDir(), "gone")), os.ErrNotExist)
}
