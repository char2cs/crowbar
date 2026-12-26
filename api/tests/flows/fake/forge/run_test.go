package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"

	"github.com/stretchr/testify/require"
)

type outcome struct {
	code   int
	stdout string
	stderr string
}

func invoke(
	t *testing.T,
	name string,
	files map[string]string,
	args ...string,
) outcome {
	t.Helper()
	dir := t.TempDir()
	for file, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600))
	}
	var stdout, stderr bytes.Buffer
	code := run(invocation.Environment{
		Name:   name,
		Args:   args,
		Lookup: flowskit.Environ{fixturesEnv: dir}.Lookup,
		Home:   t.TempDir(),
		Stdout: &stdout,
		Stderr: &stderr,
	})
	return outcome{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

const fixturesEnv = "FAKE_FORGE_DIR"

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		cli    string
		files  map[string]string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{name: "gh version", cli: "gh", args: []string{"--version"}, stdout: "gh version 0.0.0 (flows fake)\n"},
		{name: "glab version", cli: "glab", args: []string{"--version"}, stdout: "glab version 0.0.0 (flows fake)\n"},
		{name: "gh auth status", cli: "gh", args: []string{"auth", "status"}, stderr: "Logged in to fake-forge as fake (gh flows fake)\n"},
		{name: "glab auth status", cli: "glab", args: []string{"auth", "status"}, stderr: "Logged in to fake-forge as fake (glab flows fake)\n"},
		{
			name:   "gh signed out refuses calls with 4",
			cli:    "gh",
			files:  map[string]string{"gh.signed-out": ""},
			args:   []string{"pr", "list"},
			code:   4,
			stderr: "gh: not logged in (flows fake); run gh auth login\n",
		},
		{
			name:   "gh signed out auth status exits 1",
			cli:    "gh",
			files:  map[string]string{"gh.signed-out": ""},
			args:   []string{"auth", "status"},
			code:   1,
			stderr: "gh: not logged in (flows fake); run gh auth login\n",
		},
		{
			name:   "glab signed out exits 1",
			cli:    "glab",
			files:  map[string]string{"glab.signed-out": ""},
			args:   []string{"mr", "list"},
			code:   1,
			stderr: "glab: not logged in (flows fake); run glab auth login\n",
		},
		{
			name:  "signed out marker of the other cli is ignored",
			cli:   "gh",
			files: map[string]string{"glab.signed-out": ""},
			args:  []string{"api", "user"},
			stdout: `{"login":"crowbar-seed","name":"Crowbar Seed","avatar_url":""}
`,
		},
		{name: "unknown cli", cli: "tea", args: []string{"pr", "list"}, code: 2, stderr: "tea: unsupported call [pr list] (flows fake)\n"},
		{name: "gh unsupported call", cli: "gh", args: []string{"repo", "view"}, code: 2, stderr: "gh: unsupported call [repo view] (flows fake)\n"},
		{name: "glab unsupported call", cli: "glab", args: []string{"issue", "list"}, code: 2, stderr: "glab: unsupported call [issue list] (flows fake)\n"},
		{
			name:   "corrupt fixture fails",
			cli:    "gh",
			files:  map[string]string{"pull-requests.json": "{"},
			args:   []string{"api", "user"},
			code:   5,
			stderr: "load fixture pull-requests.json: unexpected end of JSON input\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := invoke(t, tt.cli, tt.files, tt.args...)
			require.Equal(t, outcome{code: tt.code, stdout: tt.stdout, stderr: tt.stderr}, got)
		})
	}
}
