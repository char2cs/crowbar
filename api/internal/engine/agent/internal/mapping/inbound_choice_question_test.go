package mapping_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestParse_AskUserQuestionBecomesAQuestionChoice(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})
	raw := []byte(`{"session_id":"s1","prompt_id":"p9","tool_name":"AskUserQuestion",
	  "tool_input":{"questions":[{"question":"Do you prefer option A or option B?",
	    "header":"Pick","options":[{"label":"A","description":"Option A"},
	    {"label":"B","description":"Option B"}],"multiSelect":false}]}}`)

	ev, err := parse(d, descriptor.HookPermission, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Equal(t, model.ChoiceQuestion, ev.Choice.Kind)
	assert.Equal(t, "Pick", ev.Choice.Title)
	assert.Equal(t, "Do you prefer option A or option B?", ev.Choice.Question)
	assert.Empty(t, ev.Choice.Options,
		"a question's options live on the question, so there is exactly one place to read them")

	require.Len(t, ev.Choice.Questions, 1)
	question := ev.Choice.Questions[0]
	assert.Equal(t, "Pick", question.Title)
	assert.Equal(t, "Do you prefer option A or option B?", question.Text)
	assert.False(t, question.Multi)
	require.Len(t, question.Options, 2)
	assert.Equal(t, model.ChoiceOptionAnswer, question.Options[0].Kind)
	assert.Equal(t, "A", question.Options[0].Label)
	assert.Equal(t, "Option A", question.Options[0].Description)
	assert.NotEqual(t, question.Options[0].ID, question.Options[1].ID,
		"an answer must be able to name one option without echoing its label")
}

func TestRegression_EveryQuestionOfAMultiQuestionPayloadIsModelled(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})

	ev, err := parse(d, descriptor.HookPermission, []byte(threeQuestionPayload))

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Equal(t, model.ChoiceQuestion, ev.Choice.Kind)
	require.Len(t, ev.Choice.Questions, 3, "three questions asked is three questions modelled")

	assert.Equal(t, "Which language?", ev.Choice.Questions[0].Text)
	assert.False(t, ev.Choice.Questions[0].Multi)
	assert.Equal(t, "Which databases?", ev.Choice.Questions[1].Text)
	assert.True(t, ev.Choice.Questions[1].Multi,
		"multiSelect rides each question, so one prompt can mix the two shapes")
	assert.Equal(t, "Deploy where?", ev.Choice.Questions[2].Text)

	assert.Empty(t, ev.Choice.Question)
	assert.Empty(t, ev.Choice.Title)

	seen := map[string]bool{}
	for _, q := range ev.Choice.Questions {
		require.NotEmpty(t, q.Options)
		for _, option := range q.Options {
			assert.False(t, seen[option.ID], "option id %q is not unique across the prompt", option.ID)
			seen[option.ID] = true
		}
	}
	assert.Len(t, seen, 7)
}

func TestParse_AMultiSelectQuestionSaysSo(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})
	raw := []byte(`{"tool_name":"AskUserQuestion","tool_input":{"questions":[
	  {"question":"which?","options":[{"label":"A"}],"multiSelect":true}]}}`)

	ev, err := parse(d, descriptor.HookPermission, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	require.Len(t, ev.Choice.Questions, 1)
	assert.True(t, ev.Choice.Questions[0].Multi)
}

func TestParse_AnAbsurdQuestionListIsModelledWithNoQuestionsAtAll(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})
	questions := make([]string, 0, 40)
	for i := range 40 {
		questions = append(questions,
			`{"question":"q`+strconv.Itoa(i)+`","options":[{"label":"yes"}]}`)
	}

	ev, err := parse(d, descriptor.HookPermission, []byte(
		`{"tool_name":"AskUserQuestion","tool_input":{"questions":[`+
			strings.Join(questions, ",")+`]}}`,
	))

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Equal(t, model.ChoiceQuestion, ev.Choice.Kind, "it is still recorded as a question")
	assert.Empty(t, ev.Choice.Questions,
		"a PARTIAL model is the defect; none at all sends the human to the terminal")
	assert.Empty(t, ev.Choice.Options)
}

func TestParse_AQuestionKeepsItsDeclaredIDAndStringChoices(t *testing.T) {
	fields := fieldMap(map[string]string{
		"prompt_id": "request_id", "questions": "questions", "question_text": "text",
		"question_id": "key", "question_choices": "options",
	})
	payload := []byte(`{"request_id":"r1","questions":[
		{"key":"lang","text":"Which?","options":["Go","Rust"]}, {"text":"Where?","options":["Here"]}]}`)

	ev, err := parse(descriptorWithFields(descriptor.HookPermission, fields), descriptor.HookPermission, payload)

	require.NoError(t, err)
	qs := ev.Choice.Questions
	require.Len(t, qs, 2)
	assert.Equal(t, "lang", qs[0].ID)
	require.Len(t, qs[0].Options, 2)
	assert.Equal(t, "Rust", qs[0].Options[1].Label)
	assert.Equal(t, "q1", qs[1].ID, "an undeclared or empty id falls back to the index")
}
