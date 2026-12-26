package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
)

func TestBlank_AnEventPatchIsEitherUnifiedOrWhollyHunkFields(t *testing.T) {
	testCases := []struct {
		name    string
		patch   payload.PatchSpec
		wantMsg string
	}{
		{
			"unified beside hunk fields",
			payload.PatchSpec{Unified: "@@", Items: "response.hunks"},
			"unified excludes",
		},
		{
			"hunk fields with a missing lines path",
			payload.PatchSpec{Items: "response.hunks", OldStart: "old", NewStart: "new"},
			"items, old_start, new_start and lines are required",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[runtimespec.HookToolPost] = event.Spec{Patch: &tc.patch}

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestBlank_ATerminalAnswerNeedsAnIDLabelAndKeys(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []terminal.PromptSpec{{
		Needle:  "trust",
		Answers: []terminal.PromptAnswerSpec{{ID: "yes", Keys: "y"}},
	}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "id, label and keys are required")
}
