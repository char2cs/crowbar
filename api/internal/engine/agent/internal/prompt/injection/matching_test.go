package injection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

const taskNotification = `<task-notification>
<task-id>aa3b60603214670cc</task-id>
<status>completed</status>
<summary>Agent "Reply with PONG" finished</summary>
<result>PONG</result>
</task-notification>`

func declaring() *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID: "claude",
		InjectedPrompts: []descriptor.InjectedPromptSpec{
			{Kind: descriptor.InjectedPromptTaskNotification, Needle: "<task-notification>"},
			{Needle: "[Subagent hand-back]"},
		},
	}
}

func TestOriginMatchesWhatTheHarnessInjects(t *testing.T) {
	cases := []struct {
		name   string
		prompt string
		want   bool
	}{
		{"the measured task notification", taskNotification, true},
		{"leading whitespace does not hide the document", "\n  " + taskNotification, true},
		{"the frame under one wrapping tag", "<wrapper from=\"x\">\n[Subagent hand-back] The report follows:\n  done\n</wrapper>", true},
		{"a delivered prompt", "Launch exactly one general-purpose subagent with the Agent tool.", false},
		{"a typed prompt", "say only the word ACK", false},
		{"a human quoting the tag mid-sentence", "why is <task-notification> showing up in my chat log?", false},
		{"the tag without its brackets", "task notification handling is broken", false},
		{"markup the human typed", "<div>why is the hand-back missing?</div>", false},
		{"a wrapper spanning lines", "<wrapper\nfrom=\"x\">[Subagent hand-back]", false},
		{"empty", "", false},
		{"blank", "   \n\t ", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := injection.NewOrigin(declaring()).MatchInjectedPrompt(tc.prompt)

			assert.Equal(t, tc.want, ok)
		})
	}
}

func TestOriginReportsTheKindOfTheSpecificDeclarationRegardlessOfOrder(t *testing.T) {
	d := &descriptor.Descriptor{
		ID: "claude",
		InjectedPrompts: []descriptor.InjectedPromptSpec{
			{Needle: "<task-"},
			{Kind: descriptor.InjectedPromptTaskNotification, Needle: "<task-notification>"},
		},
	}

	got, ok := injection.NewOrigin(d).MatchInjectedPrompt(taskNotification)

	assert.True(t, ok)
	assert.Equal(t, descriptor.InjectedPromptTaskNotification, got.Kind)
}

func TestOriginOfAProviderDeclaringNothingNeverMatches(t *testing.T) {
	cases := map[string]*descriptor.Descriptor{
		"no descriptor":       nil,
		"no injected prompts": {ID: "codex"},
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			_, ok := injection.NewOrigin(d).MatchInjectedPrompt(taskNotification)

			assert.False(t, ok)
		})
	}
}
