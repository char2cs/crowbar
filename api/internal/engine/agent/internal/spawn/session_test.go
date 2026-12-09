package spawn_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestRefusedResume(t *testing.T) {
	const want = "No conversation found with session ID: abc"
	tests := []struct {
		name     string
		id       string
		exit     int
		screen   string
		wantLine string
		refused  bool
	}{
		{name: "line under the declared exit code", id: "claude", exit: 1, screen: "loading\n  " + want + "  \nbye\n", wantLine: want, refused: true},
		{name: "exit without the line", id: "claude", exit: 1, screen: "Killed"},
		{name: "line under another exit code", id: "claude", exit: 143, screen: want},
		{name: "wrapped across rows at 80 columns", id: "claude", exit: 1, screen: strings.Repeat("0", 60) + "No conversation foun\nd with session ID: abc\n\n\n", wantLine: strings.Repeat("0", 60) + want, refused: true},
		{name: "wrapped at 20 columns", id: "claude", exit: 1, screen: "Fatal error: No conv\nersation found with\nsession ID: abc\n", wantLine: "Fatal error: " + want, refused: true},
		{name: "wrapped needle under another exit code", id: "claude", exit: 143, screen: "No conversation found\nwith session ID: abc\n"},
		{name: "codex", id: "codex", exit: 1, screen: "Error: no rollout found for thread id 019a", wantLine: "Error: no rollout found for thread id 019a", refused: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			line, refused := spawn.RefusedResume(shipped(t, tc.id), tc.exit, tc.screen)

			assert.Equal(t, tc.refused, refused)
			assert.Equal(t, tc.wantLine, line)
		})
	}
}

func TestRefusedResume_ADescriptorDeclaringNoRefusalNeverRefuses(t *testing.T) {
	_, refused := spawn.RefusedResume(probe(t, ""), 1, "No conversation found with session ID: abc")

	assert.False(t, refused)
}

func TestSessionAssignArg(t *testing.T) {
	tests := []struct {
		id   string
		want string
		ok   bool
	}{
		{id: "claude", want: "--session-id {id}", ok: true},
		{id: "codex"},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			arg, ok := spawn.SessionAssignArg(shipped(t, tc.id))

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, arg)
		})
	}
}

func TestResumeArg(t *testing.T) {
	for _, id := range []string{"claude", "codex"} {
		arg, ok := spawn.ResumeArg(shipped(t, id))

		assert.True(t, ok, id)
		assert.Contains(t, arg, "{id}", id)
	}
	_, ok := spawn.ResumeArg(probe(t, ""))
	assert.False(t, ok)
}

func TestSessionPersists(t *testing.T) {
	assert.Equal(t, "turn_end", spawn.SessionPersists(shipped(t, "codex")))
	assert.Equal(t, "turn_start", spawn.SessionPersists(shipped(t, "claude")))
}

func hermesWith(
	t *testing.T,
	rewrite func(raw string) string,
) *descriptor.Descriptor {
	t.Helper()
	source, ok := descriptor.New("").EmbeddedSource("hermes")
	require.True(t, ok)
	d, failures := descriptor.New("").Validate([]byte(rewrite(string(source.Raw))))
	require.Empty(t, failures)
	return d
}

func TestSessionPinsRelay(t *testing.T) {
	serverBlock := regexp.MustCompile(`mcp_servers: "\{mcp_servers\}"`)
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		want bool
	}{
		{name: "hermes names the relay", d: shipped(t, "hermes"), want: true},
		{name: "codex", d: shipped(t, "codex")},
		{name: "claude", d: shipped(t, "claude")},
		{name: "silent probe", d: probe(t, "")},
		{
			name: "hermes with no relay and no list",
			d: hermesWith(t, func(raw string) string {
				return strings.ReplaceAll(serverBlock.ReplaceAllString(raw, `mcp_servers: []`), "{relay_id}", "none")
			}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, spawn.SessionPinsRelay(tc.d))
		})
	}
}
