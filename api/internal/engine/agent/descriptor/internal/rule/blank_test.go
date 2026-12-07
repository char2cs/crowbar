package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestBlank_AnEventPatchIsEitherUnifiedOrWhollyHunkFields(t *testing.T) {
	testCases := []struct {
		name    string
		patch   spec.PatchSpec
		wantMsg string
	}{
		{
			"unified beside hunk fields",
			spec.PatchSpec{Unified: "@@", Items: "response.hunks"},
			"unified excludes",
		},
		{
			"hunk fields with a missing lines path",
			spec.PatchSpec{Items: "response.hunks", OldStart: "old", NewStart: "new"},
			"items, old_start, new_start and lines are required",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[spec.HookToolPost] = spec.EventSpec{Patch: &tc.patch}

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestBlank_ATerminalAnswerNeedsAnIDLabelAndKeys(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []spec.TerminalPromptSpec{{
		Needle:  "trust",
		Answers: []spec.TerminalPromptAnswerSpec{{ID: "yes", Keys: "y"}},
	}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "id, label and keys are required")
}
