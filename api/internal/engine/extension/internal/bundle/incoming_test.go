package bundle_test

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func quiet() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func queued(
	t *testing.T,
	home string,
	names ...string,
) {
	t.Helper()
	dir := filepath.Join(home, "incoming")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "failed"), 0o700))
	for _, name := range names {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600))
	}
}

type filesCase struct {
	name   string
	queued []string
	want   []string
}

func TestIncomingFiles(t *testing.T) {
	tests := []filesCase{
		{name: "no directory yet"},
		{name: "packages and requests, not temporaries", queued: []string{"a.crowbar-ext", ".tmp-1", "uninstall-a.json"}, want: []string{"a.crowbar-ext", "uninstall-a.json"}},
		{name: "the failed directory is not a file", queued: []string{"a.crowbar-ext"}, want: []string{"a.crowbar-ext"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c filesCase) check(t *testing.T) {
	home := t.TempDir()
	if c.queued != nil {
		queued(t, home, c.queued...)
	}

	paths, err := bundle.NewIncoming(home, quiet()).Files()

	require.NoError(t, err)
	require.Equal(t, c.want, baseNames(paths))
}

func baseNames(
	paths []string,
) (
	names []string,
) {
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}
	return names
}
