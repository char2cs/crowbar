package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const settingsDocument = `{"hooks":{
  "SessionStart":[{"hooks":[{"type":"command","command":"curl -K h http://x/session_start"}]}],
  "PostToolUse":[
    {"hooks":[{"type":"http","url":"http://x/tool_post","headers":{"X-Crowbar-Runner-Token":"t"}}]},
    {"matcher":"TaskUpdate","hooks":[{"type":"http","url":"http://x/plan_step"}]}
  ]},
  "statusLine":{"type":"command","command":"curl -K h http://x/telemetry"}}`

func writeFixture(
	t *testing.T,
	dir string,
	name string,
	content string,
) string {
	t.Helper()
	location := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(location, []byte(content), 0o600))
	return location
}

func TestLoadHooks(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name         string
		location     string
		wantErr      bool
		wantEvents   int
		wantPostTool int
		wantStatus   int
	}{
		{name: "none", location: ""},
		{name: "full", location: writeFixture(t, dir, "full.json", settingsDocument), wantEvents: 3, wantPostTool: 2, wantStatus: 1},
		{name: "no status line", location: writeFixture(t, dir, "plain.json", `{"hooks":{}}`)},
		{name: "missing", location: filepath.Join(dir, "missing.json"), wantErr: true},
		{name: "invalid", location: writeFixture(t, dir, "bad.json", "{"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hooks, err := LoadHooks(tc.location)
			require.Equal(t, tc.wantErr, err != nil)
			require.Len(t, hooks, tc.wantEvents)
			require.Len(t, hooks["PostToolUse"], tc.wantPostTool)
			require.Len(t, hooks["statusLine"], tc.wantStatus)
		})
	}
}

func TestLoadHooksKeepsMatchersAndHeaders(t *testing.T) {
	location := filepath.Join(t.TempDir(), "s.json")
	require.NoError(t, os.WriteFile(location, []byte(settingsDocument), 0o600))
	hooks, err := LoadHooks(location)
	require.NoError(t, err)
	require.Equal(t, "TaskUpdate", hooks["PostToolUse"][1].Matcher)
	require.Equal(t, "t", hooks["PostToolUse"][0].Hook.Headers["X-Crowbar-Runner-Token"])
}
