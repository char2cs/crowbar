package spawn_test

import (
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
