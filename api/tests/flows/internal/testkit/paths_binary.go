package testkit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	pathsBinaryMode = 0o700
	StubCrowbarDir  = "stub-crowbar"
	PathsBranch     = "if [ \"$1\" = paths ]; then printf '{\"home\":\"%s/" + StubCrowbarDir + "\"}' \"$HOME\"; exit 0; fi\n"
	pathsBinaryBody = "#!/bin/sh\n" + PathsBranch
)

func PathsBinary(
	tb testing.TB,
) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "crowbar")
	require.NoError(tb, os.WriteFile(path, []byte(pathsBinaryBody), pathsBinaryMode))
	return path
}
