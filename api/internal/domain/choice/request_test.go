package choice_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/choice"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func threeQuestions() choice.Request {
	return choice.Request{
		ID: "c1", Kind: choice.KindQuestion,
		Questions: []choice.Question{
			{ID: "q0", Text: "Which language?", Options: []choice.Option{
				{ID: "q0-answer-0", Kind: choice.OptionAnswer, Label: "Go"},
				{ID: "q0-answer-1", Kind: choice.OptionAnswer, Label: "TypeScript"},
			}},
			{
				ID: "q1", Text: "Which databases?", Multi: true,
				Options: []choice.Option{
					{ID: "q1-answer-0", Kind: choice.OptionAnswer, Label: "SQLite"},
					{ID: "q1-answer-1", Kind: choice.OptionAnswer, Label: "Redis"},
				},
			},
			{ID: "q2", Text: "Deploy where?", Options: []choice.Option{
				{ID: "q2-answer-0", Kind: choice.OptionAnswer, Label: "Local"},
			}},
		},
	}
}

func permission() choice.Request {
	return choice.Request{
		ID: "c1", Kind: choice.KindPermission, Title: "Bash",
		Options: []choice.Option{
			{ID: "allow", Kind: choice.OptionAllow, Label: "Allow"},
			{ID: "deny", Kind: choice.OptionDeny, Label: "Deny"},
		},
	}
}

func TestResolvePicks_GroupsAFlatPickListBackOntoItsQuestions(t *testing.T) {
	answers, err := threeQuestions().ResolvePicks([]string{
		"q1-answer-1", "q0-answer-0", "q1-answer-0", "q2-answer-0",
	})

	require.NoError(t, err)
	require.Len(t, answers, 3, "one answer per question, in the order they were asked")
	assert.Equal(t, "Which language?", answers[0].Question.Text)
	assert.Equal(t, []string{"Go"}, labelsOf(answers[0].Picked))
	assert.Equal(t, []string{"Redis", "SQLite"}, labelsOf(answers[1].Picked),
		"a multi-select question keeps the order the human picked in")
	assert.Equal(t, []string{"Local"}, labelsOf(answers[2].Picked))
}

func TestResolvePicks_RefusesAnAnswerThatLeavesAnyQuestionUnanswered(t *testing.T) {
	_, err := threeQuestions().ResolvePicks([]string{"q0-answer-0", "q1-answer-0"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "every question must be answered")
	assert.Contains(t, err.Error(), "Deploy where?",
		"with several questions the refusal must say WHICH one is missing")
}

func TestResolvePicks_RefusesTwoPicksOnASingleAnswerQuestion(t *testing.T) {
	_, err := threeQuestions().ResolvePicks([]string{
		"q0-answer-0", "q0-answer-1", "q1-answer-0", "q2-answer-0",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), `"Which language?" takes one answer, got 2`)
}

func TestResolvePicks_RefusesAnIdNoQuestionOffers(t *testing.T) {
	_, err := threeQuestions().ResolvePicks([]string{"q9-answer-0"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not an option on this prompt")
}

func TestResolvePicks_RefusesTheSameOptionTwice(t *testing.T) {
	_, err := threeQuestions().ResolvePicks([]string{
		"q0-answer-0", "q1-answer-0", "q1-answer-0", "q2-answer-0",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "picked more than once")
}

func TestResolvePicks_TreatsAPermissionAsOneQuestion(t *testing.T) {
	answers, err := permission().ResolvePicks([]string{"allow"})
	require.NoError(t, err)
	require.Len(t, answers, 1)
	assert.Equal(t, choice.OptionAllow, answers[0].Picked[0].Kind)

	_, err = permission().ResolvePicks([]string{"allow", "deny"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "this prompt takes one answer",
		"a permission's Title is the TOOL's name, and must not be quoted as a question")
}

func TestResolvePicks_ReadsAPromptRecordedBeforeQuestionsExisted(t *testing.T) {
	legacy := choice.Request{
		Kind: choice.KindQuestion, Question: "Which do you want?", Multi: true,
		Options: []choice.Option{
			{ID: "answer-0", Kind: choice.OptionAnswer, Label: "A"},
			{ID: "answer-1", Kind: choice.OptionAnswer, Label: "B"},
		},
	}

	answers, err := legacy.ResolvePicks([]string{"answer-0", "answer-1"})

	require.NoError(t, err)
	require.Len(t, answers, 1)
	assert.Equal(t, "Which do you want?", answers[0].Question.AnswerKey())
	assert.Equal(t, []string{"A", "B"}, labelsOf(answers[0].Picked))
}

func TestResolvePicks_HasNothingToSayAboutAPromptWithNoOptions(t *testing.T) {
	elicitation := choice.Request{Kind: choice.KindElicitation, Question: "details?"}

	answers, err := elicitation.ResolvePicks([]string{"accept"})

	require.NoError(t, err)
	assert.Empty(t, answers)
	assert.Empty(t, elicitation.AskedQuestions())
}

func TestResolvePicks_NamesAnUntitledQuestionAsThePromptItself(t *testing.T) {
	nameless := choice.Request{
		Kind: choice.KindQuestion,
		Questions: []choice.Question{
			{ID: "q0", Options: []choice.Option{{ID: "a", Kind: "answer"}}},
			{
				ID: "q1", Title: "Storage",
				Options: []choice.Option{{ID: "b", Kind: "answer"}},
			},
		},
	}

	_, err := nameless.ResolvePicks([]string{"b"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "this prompt has no answer")

	assert.Empty(t, nameless.Questions[0].AnswerKey())
	assert.Equal(t, "Storage", nameless.Questions[1].AnswerKey(),
		"the header is the key when the provider sent no question text")

	_, err = nameless.ResolvePicks([]string{"a"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"Storage" has no answer`)
}

func labelsOf(options []choice.Option) (labels []string) {
	labels = make([]string, 0, len(options))
	for _, option := range options {
		labels = append(labels, option.Label)
	}
	return labels
}
