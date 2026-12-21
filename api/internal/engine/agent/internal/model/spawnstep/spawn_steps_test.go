package spawnstep_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func positional(
	text string,
) spawn.Step {
	return spawn.Step{Verb: "pass_arg", Args: map[string]any{"positional": text}}
}

func TestBuildSteps(t *testing.T) {
	session := []spawn.Step{{Verb: "a"}}
	selected := []spawn.Step{{Verb: "b"}}
	final := []spawn.Step{{Verb: "c"}}
	got := spawnstep.BuildSteps(session, selected, final)
	require.Equal(t, []spawn.Step{{Verb: "a"}, {Verb: "b"}, {Verb: "c"}}, got)
	require.Len(t, session, 1)
}

func TestBuildStepsWithContext(t *testing.T) {
	tests := []struct {
		name    string
		context []spawn.Step
		final   []spawn.Step
		want    []spawn.Step
	}{
		{
			name:    "merges a bare positional context into the final prompt",
			context: []spawn.Step{positional("ctx")},
			final:   []spawn.Step{positional("prompt")},
			want:    []spawn.Step{positional("ctx\n\nprompt")},
		},
		{
			name:    "keeps both when there is no final positional",
			context: []spawn.Step{positional("ctx")},
			final:   nil,
			want:    []spawn.Step{positional("ctx")},
		},
		{
			name:    "keeps both when the context is not a lone positional",
			context: []spawn.Step{{Verb: "x"}},
			final:   []spawn.Step{positional("prompt")},
			want:    []spawn.Step{{Verb: "x"}, positional("prompt")},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := spawnstep.BuildStepsWithContext(nil, nil, tc.context, tc.final)
			require.Equal(t, tc.want, got)
		})
	}
}
