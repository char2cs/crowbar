package incoming_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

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

	paths, err := incoming.New(home).Files()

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

type requestCase struct {
	name    string
	request incoming.UninstallRequest
	prior   bool
}

func TestIncomingRequest(t *testing.T) {
	tests := []requestCase{
		{name: "writes the request under its id", request: incoming.UninstallRequest{ID: "quill", Version: "1.0.0", Digest: "abc"}},
		{name: "replaces an earlier request for the id", request: incoming.UninstallRequest{ID: "quill", Version: "2.0.0", Digest: "def"}, prior: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c requestCase) check(t *testing.T) {
	home := t.TempDir()
	inbox := incoming.New(home)
	if c.prior {
		require.NoError(t, inbox.Request(incoming.UninstallRequest{ID: "quill", Version: "1.0.0", Digest: "abc"}))
	}

	require.NoError(t, inbox.Request(c.request))

	got, err := incoming.ReadUninstallRequest(filepath.Join(home, "incoming", "uninstall-quill.json"))
	require.NoError(t, err)
	require.Equal(t, c.request, got)
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestIncomingRequestFailsWhenTheDirectoryCannotBeMade(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(home, []byte("x"), 0o600))

	err := incoming.New(home).Request(incoming.UninstallRequest{ID: "quill"})

	require.Error(t, err)
}

func TestIncomingDiscard(t *testing.T) {
	home := t.TempDir()
	queued(t, home, "a.crowbar-ext")
	inbox := incoming.New(home)
	path := filepath.Join(home, "incoming", "a.crowbar-ext")

	require.NoError(t, inbox.Discard(path))
	require.NoFileExists(t, path)
	require.NoError(t, inbox.Discard(path))
}

func TestIncomingQuarantineMovesTheFileToFailed(t *testing.T) {
	home := t.TempDir()
	queued(t, home, "a.crowbar-ext")
	path := filepath.Join(home, "incoming", "a.crowbar-ext")

	require.NoError(t, incoming.New(home).Quarantine(path))

	require.NoFileExists(t, path)
	require.FileExists(t, filepath.Join(home, "incoming", "failed", "a.crowbar-ext"))
}

func TestIncomingRefusesPathsOutsideTheQueue(t *testing.T) {
	home := t.TempDir()
	queued(t, home)
	outside := filepath.Join(t.TempDir(), "keep.txt")
	require.NoError(t, os.WriteFile(outside, []byte("x"), 0o600))
	inbox := incoming.New(home)

	require.ErrorIs(t, inbox.Discard(outside), fault.ErrInvalid)
	require.ErrorIs(t, inbox.Quarantine(outside), fault.ErrInvalid)
	require.FileExists(t, outside)
}

type sweepCase struct {
	name   string
	queued []string
	kept   []string
	gone   []string
}

func (c sweepCase) check(
	t *testing.T,
) {
	home := t.TempDir()
	if c.queued != nil {
		queued(t, home, c.queued...)
	}

	require.NoError(t, incoming.New(home).Sweep())

	requireEach(t, require.FileExists, home, c.kept)
	requireEach(t, require.NoFileExists, home, c.gone)
}

func requireEach(
	t *testing.T,
	assertion func(require.TestingT, string, ...any),
	home string,
	names []string,
) {
	t.Helper()
	for _, name := range names {
		assertion(t, filepath.Join(home, "incoming", name))
	}
}

func TestIncomingSweep(t *testing.T) {
	tests := []sweepCase{
		{name: "no directory yet"},
		{
			name:   "only half written files directly in the queue are removed",
			queued: []string{".tmp-1", ".tmp-2", "a.crowbar-ext", "uninstall-a.json", "failed/.tmp-3", "failed/b.crowbar-ext"},
			kept:   []string{"a.crowbar-ext", "uninstall-a.json", "failed/.tmp-3", "failed/b.crowbar-ext"},
			gone:   []string{".tmp-1", ".tmp-2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestIncomingFolderIsMadeWhenItIsMissing(t *testing.T) {
	home := t.TempDir()

	dir, err := incoming.New(home).Folder()

	require.NoError(t, err)
	assert.DirExists(t, dir)
	assert.Equal(t, home, filepath.Dir(dir))
}

func TestIncomingFolderFailsWhereItCannotExist(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(home, []byte("x"), 0o600))

	_, err := incoming.New(home).Folder()

	require.Error(t, err)
}
