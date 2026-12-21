package spawnplan_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func rowContaining(
	output string,
	needle string,
) (
	string,
	bool,
) {
	for _, row := range strings.Split(output, "\n") {
		if strings.Contains(row, needle) {
			return row, true
		}
	}
	return "", false
}

func TestRefusedResume_AnExitCodeAndANeedleRefuseTheResume(t *testing.T) {
	const want = "No conversation found with session ID: abc"

	line, refused := spawnplan.RefusedResume(shipped(t, "claude"), 1, "loading\n"+want+"\nbye\n", rowContaining)

	assert.True(t, refused)
	assert.Equal(t, want, line)
}

func TestRefusedResume_AnotherExitCodeNeverRefuses(t *testing.T) {
	_, refused := spawnplan.RefusedResume(shipped(t, "claude"), 143, "No conversation found with session ID: abc", rowContaining)

	assert.False(t, refused)
}

func TestRefusedResume_ADescriptorDeclaringNoRefusalNeverRefuses(t *testing.T) {
	_, refused := spawnplan.RefusedResume(probe(t, ""), 1, "No conversation found with session ID: abc", rowContaining)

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
			arg, ok := spawnplan.SessionAssignArg(shipped(t, tc.id))

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, arg)
		})
	}
}

func TestResumeArg(t *testing.T) {
	for _, id := range []string{"claude", "codex"} {
		arg, ok := spawnplan.ResumeArg(shipped(t, id))

		assert.True(t, ok, id)
		assert.Contains(t, arg, "{id}", id)
	}
	_, ok := spawnplan.ResumeArg(probe(t, ""))
	assert.False(t, ok)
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
			assert.Equal(t, tc.want, spawnplan.SessionPinsRelay(tc.d))
		})
	}
}
