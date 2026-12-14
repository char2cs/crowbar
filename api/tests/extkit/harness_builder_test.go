package extkit_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

type recordedRun struct {
	calls  [][]string
	output func(args []string) error
}

func (r *recordedRun) run(
	_ context.Context,
	_ string,
	name string,
	args ...string,
) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return r.output(args)
}

func writeGuest(
	t *testing.T,
	marker string,
	extra ...string,
) string {
	t.Helper()
	dir := t.TempDir()
	writeManifest(t, dir, "id: sample\nversion: 1.0.0\nworld: crowbar:extension/extension@1.0.0\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, marker), nil, 0o600))
	for _, name := range extra {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, name), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name, "f.json"), []byte("{}"), 0o600))
	}
	return dir
}

func outputArg(
	args []string,
) string {
	for index, arg := range args {
		if arg == "-o" {
			return args[index+1]
		}
	}
	return ""
}

func writeRustOutput(
	args []string,
) error {
	if args[0] == "component" {
		return os.WriteFile(outputArg(args), []byte("rust"), 0o600)
	}
	target := filepath.Join(args[len(args)-1], "wasm32-unknown-unknown", "release")
	if err := os.MkdirAll(target, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "guest.wasm"), []byte("rust"), 0o600)
}

func TestBuildTinyGo(t *testing.T) {
	guest := writeGuest(t, "go.mod", "tools", "wit")
	recorded := &recordedRun{output: func(args []string) error {
		return os.WriteFile(outputArg(args), []byte("wasm"), 0o600)
	}}
	out := t.TempDir()
	path, err := extkit.NewHarnessBuilder(recorded.run).Build(context.Background(), guest, out)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(out, "sample-1.0.0.crowbar-ext"), path)
	require.Equal(t, "tinygo", recorded.calls[0][0])
	require.Contains(t, strings.Join(recorded.calls[0], " "), "-wit-world crowbar:extension/extension@1.0.0")
	entries := readArchive(t, path)
	require.Equal(t, "wasm", entries["extension.wasm"])
	require.Equal(t, "{}", entries["tools/f.json"])
	require.NotContains(t, entries, "wit/f.json")
	require.NoDirExists(t, filepath.Join(out, ".work", "sample"))
}

func TestBuildRust(t *testing.T) {
	guest := writeGuest(t, "Cargo.toml", "events")
	recorded := &recordedRun{output: writeRustOutput}
	path, err := extkit.NewHarnessBuilder(recorded.run).Build(context.Background(), guest, t.TempDir())
	require.NoError(t, err)
	require.Equal(t, "cargo", recorded.calls[0][0])
	require.Equal(t, "wasm-tools", recorded.calls[1][0])
	require.Equal(t, "rust", readArchive(t, path)["extension.wasm"])
}

func guestWithoutBuildFile(
	t *testing.T,
) string {
	t.Helper()
	return writeGuest(t, "README")
}

func guestThatBuildsNothing(
	t *testing.T,
) string {
	t.Helper()
	return writeGuest(t, "Cargo.toml")
}

func guestWithoutManifest(
	t *testing.T,
) string {
	t.Helper()
	return t.TempDir()
}

func TestBuildRefusals(t *testing.T) {
	tests := []struct {
		name    string
		guest   func(t *testing.T) string
		wantErr error
	}{
		{name: "no guest", guest: guestWithoutBuildFile, wantErr: extkit.ErrNoGuest},
		{name: "no output", guest: guestThatBuildsNothing, wantErr: extkit.ErrGuestOutput},
		{name: "no manifest", guest: guestWithoutManifest, wantErr: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireBuildRefused(t, tt.guest(t), tt.wantErr)
		})
	}
}

func requireBuildRefused(
	t *testing.T,
	guest string,
	wantErr error,
) {
	t.Helper()
	recorded := &recordedRun{output: func([]string) error { return nil }}
	_, err := extkit.NewHarnessBuilder(recorded.run).Build(context.Background(), guest, t.TempDir())
	require.ErrorIs(t, err, wantErr)
}
