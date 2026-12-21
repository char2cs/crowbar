package testkit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	pathsBinaryMode = 0o700
	pathsBinaryBody = "#!/bin/sh\nprintf '{\"home\":\"%s/stub-crowbar\"}' \"$HOME\"\n"
)

func PathsBinary(
	tb testing.TB,
) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "crowbar")
	require.NoError(tb, os.WriteFile(path, []byte(pathsBinaryBody), pathsBinaryMode))
	return path
}
