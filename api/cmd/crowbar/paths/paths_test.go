package paths

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func runPaths(
	t *testing.T,
) (
	string,
	error,
) {
	t.Helper()
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"paths"})
	err := root.Execute()
	return out.String(), err
}

func TestPathsCmd(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{name: "prints home, socket and log as JSON", run: printsPaths},
		{name: "fails on a relative home", run: failsOnRelativeHome},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func printsPaths(t *testing.T) {
	t.Helper()
	h := testutil.FixtureHome(t)
	t.Setenv(home.EnvVar, h.Root())

	out, err := runPaths(t)

	require.NoError(t, err)
	dec := json.NewDecoder(strings.NewReader(out))
	var got map[string]string
	require.NoError(t, dec.Decode(&got))
	assert.Equal(t, map[string]string{
		"home": h.Root(), "socket": h.Socket(), "log": filepath.Join(h.Root(), "logs", "daemon.log"),
	}, got)
	require.ErrorIs(t, dec.Decode(new(any)), io.EOF)
}

func failsOnRelativeHome(t *testing.T) {
	t.Helper()
	t.Setenv(home.EnvVar, "rel")

	out, err := runPaths(t)

	require.ErrorContains(t, err, "absolute")
	assert.Empty(t, out)
}

func newRootCmd() (
	root *cobra.Command,
) {
	root = &cobra.Command{Use: "crowbar"}
	root.AddCommand(Command())
	return root
}
