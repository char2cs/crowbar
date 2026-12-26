package spawn_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func TestClearEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		names   []string
		want    []string
	}{
		{"removes the named variable", []string{"A=1", "B=2"}, []string{"A"}, []string{"B=2"}},
		{"keeps everything when nothing is named", []string{"A=1"}, nil, []string{"A=1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, spawn.ClearEnv(tc.environ, tc.names))
		})
	}
}

func TestTerminalMatchersFindNothingOnABlankScreen(t *testing.T) {
	d := loadCodex(t)

	_, notice := spawn.MatchTerminalNotice(d, "")
	_, prompt := spawn.MatchTerminalPrompt(d, "")

	assert.False(t, notice)
	assert.False(t, prompt)
}

func TestDescriptorQueriesAnswerWithoutPanicking(t *testing.T) {
	d := loadCodex(t)
	assert.NotPanics(t, func() {
		spawn.ResumeArg(d)
		spawn.SessionAssignArg(d)
		spawn.SessionPinsRelay(d)
		spawn.FreshPromptSteps(d)
		spawn.ResumePromptSteps(d)
		spawn.RefusedResume(d, 0, "")
	})
}

func TestConstructorsBuild(t *testing.T) {
	tests := []struct {
		name string
		got  any
	}{
		{"launcher", spawn.NewLauncher()},
		{"runner", spawn.NewRunner(spawn.RunnerOptions{})},
		{"probe executor", spawn.NewProbeExecutor(nil, nil, nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
}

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
			line, refused := spawn.RefusedResume(shippedDescriptor(t, tc.id), tc.exit, tc.screen)

			assert.Equal(t, tc.refused, refused)
			assert.Equal(t, tc.wantLine, line)
		})
	}
}

func shippedDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}
