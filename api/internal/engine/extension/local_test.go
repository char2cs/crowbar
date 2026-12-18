package extension_test

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
)

const oversizedPackage = 33 << 20

type fileKind int

const (
	goodPackage fileKind = iota
	notAPackage
	overTheLimit
	missingFile
)

func newLocal(
	home string,
) *local.Local {
	return local.New(home, filepath.Join(home, "extension.db"), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func queuedNames(
	t *testing.T,
	home string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (k fileKind) path(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	switch k {
	case goodPackage:
		return packageOf(t)
	case notAPackage:
		return writeFile(t, filepath.Join(dir, "broken.crowbar-ext"), []byte("nope"))
	case overTheLimit:
		path := writeFile(t, filepath.Join(dir, "big.crowbar-ext"), nil)
		require.NoError(t, os.Truncate(path, oversizedPackage))
		return path
	case missingFile:
		return filepath.Join(dir, "gone.crowbar-ext")
	}
	return ""
}

func writeFile(
	t *testing.T,
	path string,
	content []byte,
) string {
	t.Helper()
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

type queueCase struct {
	name       string
	kind       fileKind
	want       local.Queued
	wantQueued []string
	wantExit   int
}

func TestLocalQueue(t *testing.T) {
	tests := []queueCase{
		{name: "a good package is queued under its own name", kind: goodPackage, want: local.Queued{ID: demoID, Version: "1.0.0"}, wantQueued: []string{queuedPackageName}},
		{name: "a file that is not a package is refused", kind: notAPackage, wantExit: 10},
		{name: "a package over the limit is refused before any copy", kind: overTheLimit, wantExit: 10},
		{name: "a missing file fails", kind: missingFile, wantExit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c queueCase) check(t *testing.T) {
	home := t.TempDir()

	got, err := newLocal(home).Queue(t.Context(), c.kind.path(t))

	require.Equal(t, c.want, got)
	require.Equal(t, c.wantQueued, queuedNames(t, home))
	if c.wantExit == 0 {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	require.Equal(t, c.wantExit, extension.ExitOf(err.Error()))
}

func TestLocalRequestUninstall(t *testing.T) {
	home := t.TempDir()

	err := newLocal(home).RequestUninstall(extension.UninstallRequest{ID: "demo", Version: "1.0.0", Digest: "abc"})

	require.NoError(t, err)
	require.Equal(t, []string{queuedRequestName}, queuedNames(t, home))
}

type authorCase struct {
	name      string
	installed bool
	want      string
}

func TestLocalAuthor(t *testing.T) {
	tests := []authorCase{
		{name: "the installed manifest names its author", installed: true, want: "Tester"},
		{name: "nothing installed has no author"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	r := newRig(t)
	if c.installed {
		_, err := r.ext.Install(t.Context(), packageOf(t))
		require.NoError(t, err)
	}

	got, err := newLocal(r.home).Author(demoID)

	require.NoError(t, err)
	require.Equal(t, c.want, got)
}
