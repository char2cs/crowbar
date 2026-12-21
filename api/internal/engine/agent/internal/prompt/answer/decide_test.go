package answer_test

import (
	"testing"

	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/activity"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
)

func permissionChoice() activity.Choice {
	return activity.Choice{
		ID:    choiceOne,
		Multi: true,
		Options: []activity.ChoiceOption{
			{ID: allowOption, Kind: modelchoice.OptionAllow, Label: "Allow"},
			{ID: denyOption, Kind: modelchoice.OptionDeny, Label: "Deny"},
			{ID: "opt-idea", Kind: modelchoice.OptionSuggestion, Label: "Idea"},
		},
	}
}

func questionChoice() activity.Choice {
	return activity.Choice{
		ID: choiceOne,
		Questions: []activity.ChoiceQuestion{
			{ID: "q1", Text: "Which one?", Options: []activity.ChoiceOption{
				{ID: "a", Kind: modelchoice.OptionAnswer, Label: "Alpha"},
				{ID: "b", Kind: modelchoice.OptionAnswer, Label: "Beta"},
			}},
			{ID: "q2", Text: "Which many?", Multi: true, Options: []activity.ChoiceOption{
				{ID: "c", Kind: modelchoice.OptionAnswer, Label: "Gamma"},
				{ID: "d", Kind: modelchoice.OptionAnswer, Label: "Delta"},
			}},
			{ID: "q3", Options: []activity.ChoiceOption{
				{ID: "e", Kind: modelchoice.OptionAnswer, Label: "Epsilon"},
			}},
		},
	}
}

type refusedDecision struct {
	name    string
	choice  activity.Choice
	options []string
}

func (tc refusedDecision) check(
	t *testing.T,
) {
	_, err := answer.Decide(tc.choice, tc.options, "", nil)

	require.Error(t, err)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestDecideRefusesAnAnswerThatCannotBeExpressed(t *testing.T) {
	cases := []refusedDecision{
		{"no option named", permissionChoice(), nil},
		{"an option the choice does not offer", permissionChoice(), []string{"opt-nonsense"}},
		{"options of two kinds", permissionChoice(), []string{allowOption, denyOption}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type decisionCase struct {
	name    string
	choice  activity.Choice
	options []string
	reason  string
	want    modelanswer.Decision
}

func (tc decisionCase) check(
	t *testing.T,
) {
	got, err := answer.Decide(tc.choice, tc.options, tc.reason, []byte("body"))

	require.NoError(t, err)
	assert.Equal(t, tc.want, got)
}

func TestDecide(t *testing.T) {
	cases := []decisionCase{
		{
			"an allow carries its reason and content", permissionChoice(),
			[]string{allowOption},
			"because",
			modelanswer.Decision{Key: modelchoice.OptionAllow, Reason: "because", Content: []byte("body")},
		},
		{
			"a deny states what the user said", permissionChoice(),
			[]string{denyOption},
			"  too risky ",
			modelanswer.Decision{Key: modelchoice.OptionDeny, Reason: "The user denied this request and said: too risky", Content: []byte("body")},
		},
		{
			"a deny without a reason", permissionChoice(),
			[]string{denyOption},
			" ",
			modelanswer.Decision{Key: modelchoice.OptionDeny, Reason: "The user denied this request", Content: []byte("body")},
		},
		{
			"a suggestion keeps the picked ids", permissionChoice(),
			[]string{"opt-idea"},
			"",
			modelanswer.Decision{Key: modelchoice.OptionSuggestion, Picked: []string{"opt-idea"}, Content: []byte("body")},
		},
		{
			"answers are keyed by question", questionChoice(),
			[]string{"a", "c", "d", "e"},
			"",
			modelanswer.Decision{Key: modelchoice.OptionAnswer, Content: []byte("body"), Answers: map[string]any{
				"Which one?":  "Alpha",
				"Which many?": []any{"Gamma", "Delta"},
			}},
		},
		{
			"an option of a choice with no questions is its own key",
			activity.Choice{ID: choiceOne},
			[]string{"free"},
			"",
			modelanswer.Decision{Key: "free", Content: []byte("body")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
