package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"

	"github.com/stretchr/testify/require"
)

func writeModuleFile(
	t *testing.T,
	root string,
	rel string,
	body string,
) {
	t.Helper()
	path := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func TestBuilderBuild(t *testing.T) {
	api := t.TempDir()
	writeModuleFile(t, api, "go.mod", "module probe\n\ngo 1.21\n")
	writeModuleFile(t, api, "cmd/crowbar/main.go", "package main\n\nfunc main() { hooked() }\n")
	writeModuleFile(t, api, "cmd/crowbar/hooks.go", "//go:build testhooks && noEmbed\n\npackage main\n\nfunc hooked() {}\n")
	out := t.TempDir()

	binary, err := daemon.Builder{APIDir: api, OutDir: out}.Build(context.Background())

	require.NoError(t, err)
	require.Equal(t, filepath.Join(out, "crowbar"), binary.Path)
	require.FileExists(t, binary.Path)
}

func TestBuilderBuildFailure(t *testing.T) {
	_, err := daemon.Builder{APIDir: t.TempDir(), OutDir: t.TempDir()}.Build(context.Background())
	require.Error(t, err)
}
