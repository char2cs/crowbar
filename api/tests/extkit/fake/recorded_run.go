package fake

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

type RecordedRun struct {
	Calls  [][]string
	Output func(args []string) error
}

func (r *RecordedRun) Run(
	_ context.Context,
	_ string,
	name string,
	args ...string,
) error {
	r.Calls = append(r.Calls, append([]string{name}, args...))
	return r.Output(args)
}

func WriteRustOutput(
	args []string,
) error {
	target := filepath.Join(args[len(args)-1], "wasm32-wasip2", "release")
	if err := os.MkdirAll(target, config.DirMode); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "guest.wasm"), []byte("rust"), config.FileMode)
}

func WriteManifest(
	t *testing.T,
	dir string,
	body string,
) string {
	t.Helper()
	path := filepath.Join(dir, "crowbar.extension.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), config.FileMode))
	return path
}

func ReadArchive(
	t *testing.T,
	path string,
) (
	entries map[string]string,
) {
	t.Helper()
	reader, err := zip.OpenReader(path)
	require.NoError(t, err)
	defer func() { require.NoError(t, reader.Close()) }()
	entries = map[string]string{}
	for _, file := range reader.File {
		opened, openErr := file.Open()
		require.NoError(t, openErr)
		body, readErr := io.ReadAll(opened)
		require.NoError(t, readErr)
		require.NoError(t, opened.Close())
		entries[file.Name] = string(body)
	}
	return entries
}
