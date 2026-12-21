package choicemap_test

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/choicemap"
	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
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
	assert.Equal(t, choice.KindQuestion, ev.Choice.Kind)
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
	assert.Equal(t, choice.OptionAnswer, question.Options[0].Kind)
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
	assert.Equal(t, choice.KindQuestion, ev.Choice.Kind)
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
	assert.Equal(t, choice.KindQuestion, ev.Choice.Kind, "it is still recorded as a question")
	assert.Empty(t, ev.Choice.Questions,
		"a PARTIAL model is the defect; none at all sends the human to the terminal")
	assert.Empty(t, ev.Choice.Options)
}

func TestParse_AQuestionKeepsItsDeclaredIDAndStringChoices(t *testing.T) {
	fields := fieldMap(map[string]string{
		"prompt_id": "request_id", "questions": "questions", "question_text": "text",
		"question_id": "key", "question_choices": "options",
	})
	body := []byte(`{"request_id":"r1","questions":[
		{"key":"lang","text":"Which?","options":["Go","Rust"]}, {"text":"Where?","options":["Here"]}]}`)

	ev, err := parse(descriptorWithFields(descriptor.HookPermission, fields), descriptor.HookPermission, body)

	require.NoError(t, err)
	qs := ev.Choice.Questions
	require.Len(t, qs, 2)
	assert.Equal(t, "lang", qs[0].ID)
	require.Len(t, qs[0].Options, 2)
	assert.Equal(t, "Rust", qs[0].Options[1].Label)
	assert.Equal(t, "q1", qs[1].ID, "an undeclared or empty id falls back to the index")
}

func probeDescriptor(
	events map[string]map[string]string,
	require_ ...string,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{}}
	d.Runtime.Hooks.Format = "json"
	d.Runtime.Hooks.RequirePayloadFields = require_
	for canonical, fields := range events {
		d.Events[canonical] = descriptor.EventSpec{In: descriptor.WireRef{canonical}, Map: fieldMap(fields)}
	}
	return d
}

func permissionMap() map[string]string {
	return map[string]string{
		"session_id":      "session_id",
		"message":         "tool_name",
		"prompt_id":       "prompt_id",
		"tool_name":       "tool_name",
		"tool_input":      "tool_input",
		"suggestions":     "permission_suggestions",
		"suggestion_type": "type",

		"suggestion_label.addRules":       "Add a permanent rule for this",
		"suggestion_label.addDirectories": "Allow this directory from now on",
		"suggestion_label.setMode":        "Switch to a more permissive mode",
		"suggestion_label.default":        "A broader permission than this one",
		"questions":                       "tool_input.questions",
		"question_title":                  "header",
		"question_text":                   "question",
		"question_options":                "options",
		"question_multi":                  "multiSelect",
		"option_label":                    "label",
		"option_description":              "description",
	}
}

const threeQuestionPayload = `{
  "session_id":"s1","prompt_id":"p3","hook_event_name":"PermissionRequest",
  "tool_name":"AskUserQuestion",
  "tool_input":{"questions":[
    {"question":"Which language?","header":"Language","multiSelect":false,
     "options":[{"label":"Go","description":"the daemon"},{"label":"TypeScript"}]},
    {"question":"Which databases?","header":"Storage","multiSelect":true,
     "options":[{"label":"SQLite"},{"label":"Postgres"},{"label":"Redis"}]},
    {"question":"Deploy where?","header":"Target","multiSelect":false,
     "options":[{"label":"Local"},{"label":"Cloud"}]}]}}`

func fieldMap(fields map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(fields))
	for k, v := range fields {
		out[k] = descriptor.Paths(v)
	}
	return out
}

func descriptorWithFields(
	canonical string,
	fields descriptor.FieldMap,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		canonical: {In: descriptor.WireRef{canonical}, Map: fields},
	}}
	d.Runtime.Hooks.Format = "json"
	return d
}

func parse(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
) (
	event modelcanonical.Event,
	err error,
) {
	return parseOn(d, canonical, raw, descriptor.ChannelHooks)
}

func parseOn(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
	channel descriptor.Channel,
) (
	event modelcanonical.Event,
	err error,
) {
	var decoded map[string]any
	if err = json.Unmarshal(raw, &decoded); err != nil {
		return modelcanonical.Event{}, err
	}
	fields, declared := d.EventFieldsFor(canonical, channel)
	if !declared {
		return modelcanonical.Event{}, errors.New("undeclared event")
	}
	source := payload.Payload[descriptor.Expr]{
		Canonical: canonical,
		Fields:    fields,
		Decoded:   decoded,
		Resolve:   resolveForTest,
	}
	event = modelcanonical.Event{SessionID: source.Get("session_id"), Message: source.Get("message")}
	switch canonical {
	case descriptor.HookPermission:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptPermission, Detail: event.Message}
		event.Choice = choicemap.PermissionChoice(source)
	case descriptor.HookElicitation:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptElicitation, Detail: event.Message}
		event.Choice = choicemap.ElicitationChoice(source, event.Message)
	}
	if event.Choice == nil || event.Choice.Kind != choice.KindToolPermission {
		return event, nil
	}
	event.Choice.Options = append(
		event.Choice.Options,
		choicemap.SuggestionOptions(source, source.List(fields["suggestions"]))...,
	)
	choicemap.MarkReasons(event.Choice.Options, d, canonical)
	return event, nil
}

func resolveForTest(
	doc map[string]any,
	expr descriptor.Expr,
) (
	value any,
	found bool,
) {
	for _, branch := range expr {
		candidate, ok := mapwalk.Walk(doc, branch.Source())
		if !ok {
			continue
		}
		if !emptyForTest(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func emptyForTest(value any) bool {
	text, isText := value.(string)
	if isText {
		return text == ""
	}
	return value == nil
}
