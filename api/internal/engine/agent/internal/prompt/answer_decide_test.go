package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func permissionChoice() domain.ActivityChoice {
	return domain.ActivityChoice{
		ID:    choiceOne,
		Multi: true,
		Options: []domain.ActivityChoiceOption{
			{ID: allowOption, Kind: model.ChoiceOptionAllow, Label: "Allow"},
			{ID: denyOption, Kind: model.ChoiceOptionDeny, Label: "Deny"},
			{ID: "opt-idea", Kind: model.ChoiceOptionSuggestion, Label: "Idea"},
		},
	}
}

func questionChoice() domain.ActivityChoice {
	return domain.ActivityChoice{
		ID: choiceOne,
		Questions: []domain.ActivityChoiceQuestion{
			{ID: "q1", Text: "Which one?", Options: []domain.ActivityChoiceOption{
				{ID: "a", Kind: model.ChoiceOptionAnswer, Label: "Alpha"},
				{ID: "b", Kind: model.ChoiceOptionAnswer, Label: "Beta"},
			}},
			{ID: "q2", Text: "Which many?", Multi: true, Options: []domain.ActivityChoiceOption{
				{ID: "c", Kind: model.ChoiceOptionAnswer, Label: "Gamma"},
				{ID: "d", Kind: model.ChoiceOptionAnswer, Label: "Delta"},
			}},
			{ID: "q3", Options: []domain.ActivityChoiceOption{
				{ID: "e", Kind: model.ChoiceOptionAnswer, Label: "Epsilon"},
			}},
		},
	}
}

type refusedDecision struct {
	name    string
	choice  domain.ActivityChoice
	options []string
}

func (tc refusedDecision) check(
	t *testing.T,
) {
	_, err := prompt.Decide(tc.choice, tc.options, "", nil)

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
	choice  domain.ActivityChoice
	options []string
	reason  string
	want    model.AnswerDecision
}

func (tc decisionCase) check(
	t *testing.T,
) {
	got, err := prompt.Decide(tc.choice, tc.options, tc.reason, []byte("body"))

	require.NoError(t, err)
	assert.Equal(t, tc.want, got)
}

func TestDecide(t *testing.T) {
	cases := []decisionCase{
		{
			"an allow carries its reason and content", permissionChoice(),
			[]string{allowOption},
			"because",
			model.AnswerDecision{Key: model.ChoiceOptionAllow, Reason: "because", Content: []byte("body")},
		},
		{
			"a deny states what the user said", permissionChoice(),
			[]string{denyOption},
			"  too risky ",
			model.AnswerDecision{Key: model.ChoiceOptionDeny, Reason: "The user denied this request and said: too risky", Content: []byte("body")},
		},
		{
			"a deny without a reason", permissionChoice(),
			[]string{denyOption},
			" ",
			model.AnswerDecision{Key: model.ChoiceOptionDeny, Reason: "The user denied this request", Content: []byte("body")},
		},
		{
			"a suggestion keeps the picked ids", permissionChoice(),
			[]string{"opt-idea"},
			"",
			model.AnswerDecision{Key: model.ChoiceOptionSuggestion, Picked: []string{"opt-idea"}, Content: []byte("body")},
		},
		{
			"answers are keyed by question", questionChoice(),
			[]string{"a", "c", "d", "e"},
			"",
			model.AnswerDecision{Key: model.ChoiceOptionAnswer, Content: []byte("body"), Answers: map[string]any{
				"Which one?":  "Alpha",
				"Which many?": []any{"Gamma", "Delta"},
			}},
		},
		{
			"an option of a choice with no questions is its own key",
			domain.ActivityChoice{ID: choiceOne},
			[]string{"free"},
			"",
			model.AnswerDecision{Key: "free", Content: []byte("body")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestRefusalKey(t *testing.T) {
	assert.Equal(t, "decline", prompt.RefusalKey(model.HookElicitation))
	assert.Equal(t, "deny", prompt.RefusalKey(model.HookPermission))
}
