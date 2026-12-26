package answerrender_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func answering() (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{
		ID: "vendor",
		Events: map[string]descriptor.EventSpec{
			"permission": {
				Ask:            descriptor.WireRef{"PermissionRequest"},
				TimeoutSeconds: 270,
				AnswersInto:    "answers",
				Map: descriptor.FieldMap{
					"tool_name":  descriptor.Paths("tool_name"),
					"tool_input": descriptor.Paths("tool_input"),
				},
				Reply: map[string]string{
					"allow": `{"hookSpecificOutput":{"hookEventName":"PermissionRequest",` +
						`"decision":{"behavior":"allow"}}}`,
					"deny": `{"hookSpecificOutput":{"hookEventName":"PermissionRequest",` +
						`"decision":{"behavior":"deny","message":{reason_json}}}}`,
					"answer": `{"hookSpecificOutput":{"hookEventName":"PermissionRequest",` +
						`"decision":{"behavior":"allow","updatedInput":{tool_input_json}}}}`,
				},
			},
			"elicitation": {
				Ask:            descriptor.WireRef{"Elicitation"},
				TimeoutSeconds: 270,
				Reply: map[string]string{
					"accept": `{"hookSpecificOutput":{"hookEventName":"Elicitation",` +
						`"action":"accept","content":{content_json}}}`,
				},
			},
		},
	}
	d.Runtime.Hooks.Format = "json"
	return d
}

func withReply(
	d *descriptor.Descriptor,
	reply map[string]string,
) *descriptor.Descriptor {
	event := d.Events["permission"]
	event.TimeoutSeconds = 5
	event.Reply = reply
	d.Events["permission"] = event
	return d
}

func askUserQuestionPayload() []byte {
	return []byte(`{
	  "session_id":"s1","prompt_id":"2819fe04","hook_event_name":"PermissionRequest",
	  "tool_name":"AskUserQuestion",
	  "tool_input":{"questions":[{"question":"Which option do you prefer?","header":"Choice",
	    "options":[{"label":"Option A"},{"label":"Option B"}],"multiSelect":false}]}
	}`)
}

func TestAnswerRenderer_AnswerCapabilityIsAbsentWhereNothingIsAnswerable(t *testing.T) {
	tests := []struct {
		name  string
		d     *descriptor.Descriptor
		event string
	}{
		{name: "no answer block", d: &descriptor.Descriptor{ID: "silent"}, event: "permission"},
		{name: "nil descriptor", d: nil, event: "permission"},
		{name: "undeclared event", d: answering(), event: "tool_pre"},
		{
			name:  "blank templates",
			d:     withReply(answering(), map[string]string{"allow": "   ", "deny": ""}),
			event: "permission",
		},
		{name: "empty reply map", d: withReply(answering(), nil), event: "permission"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, ok := newRenderer(test.d).AnswerCapability(test.event)

			assert.False(t, ok)
		})
	}
}

func TestAnswerRenderer_AnswerCapabilityReportsSortedKeysAndTheDeclaredBudget(t *testing.T) {
	capability, ok := newRenderer(answering()).AnswerCapability("permission")

	require.True(t, ok)
	assert.Equal(t, []string{"allow", "answer", "deny"}, capability.Keys)
	assert.Equal(t, 270*time.Second, capability.Wait)
	assert.True(t, capability.Accepts("deny"))
	assert.False(t, capability.Accepts("suggestion"))
}

func TestAnswerRenderer_RenderAnswerAllowIsTheProvidersWrappedShape(t *testing.T) {
	out, err := newRenderer(answering()).RenderAnswer(
		"permission", nil, answer.Decision{Key: "allow"},
	)

	require.NoError(t, err)
	assert.JSONEq(t,
		`{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow"}}}`,
		string(out))
}

func TestAnswerRenderer_RenderAnswerDenyCarriesTheReasonAsAJSONString(t *testing.T) {
	out, err := newRenderer(answering()).RenderAnswer(
		"permission", nil, answer.Decision{Key: "deny", Reason: `no "rm -rf" here` + "\n"},
	)

	require.NoError(t, err)
	var decoded struct {
		HookSpecificOutput struct {
			Decision struct {
				Message string `json:"message"`
			} `json:"decision"`
		} `json:"hookSpecificOutput"`
	}
	require.NoError(t, json.Unmarshal(out, &decoded))
	assert.Equal(t, `no "rm -rf" here`+"\n", decoded.HookSpecificOutput.Decision.Message)
}

func TestAnswerRenderer_RenderAnswerRefusals(t *testing.T) {
	tests := []struct {
		name     string
		d        *descriptor.Descriptor
		event    string
		decision answer.Decision
		want     error
	}{
		{
			name: "decision with no template", d: answering(), event: "permission",
			decision: answer.Decision{Key: "suggestion"}, want: answerrender.ErrUnsupportedDecision,
		},
		{
			name: "event with no answer channel", d: answering(), event: "tool_pre",
			decision: answer.Decision{Key: "allow"}, want: answerrender.ErrNotAnswerable,
		},
		{
			name: "nil descriptor", d: nil, event: "permission",
			decision: answer.Decision{Key: "allow"}, want: answerrender.ErrNotAnswerable,
		},
		{
			name:     "template rendering invalid JSON",
			d:        withReply(answering(), map[string]string{"allow": `{"decision":`}),
			event:    "permission",
			decision: answer.Decision{Key: "allow"},
			want:     answerrender.ErrMalformedAnswer,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newRenderer(test.d).RenderAnswer(test.event, nil, test.decision)

			require.ErrorIs(t, err, test.want)
		})
	}
}

func TestAnswerRenderer_RenderAnswerRefusesAnOversizedAnswer(t *testing.T) {
	huge := map[string]any{"questions": strings.Repeat("x", 300<<10)}
	body, err := json.Marshal(map[string]any{"tool_input": huge})
	require.NoError(t, err)

	_, err = newRenderer(answering()).RenderAnswer(
		"permission", body, answer.Decision{Key: "answer", Answers: map[string]any{"q": "a"}},
	)

	require.ErrorIs(t, err, answerrender.ErrMalformedAnswer)
}

func TestAnswerRenderer_EndsAtAction(t *testing.T) {
	d := &descriptor.Descriptor{Events: map[string]descriptor.EventSpec{
		descriptor.HookMessageDelta: {EndsAtAction: true},
	}}

	assert.True(t, newRenderer(d).EndsAtAction())
	assert.False(t, newRenderer(&descriptor.Descriptor{}).EndsAtAction())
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

func suggestionsForTest(
	d *descriptor.Descriptor,
) func(
	canonical string,
	decoded map[string]any,
) []any {
	return func(
		canonical string,
		decoded map[string]any,
	) (
		out []any,
	) {
		event, ok := d.Events[canonical]
		if !ok {
			return nil
		}
		reader := payload.Payload[descriptor.Expr]{Decoded: decoded, Resolve: resolveForTest}
		if offered := reader.List(event.Map["suggestions"]); len(offered) > 0 {
			return offered
		}
		declared := event.ToolSuggestions[reader.String(event.Map["tool_name"])]
		out = make([]any, len(declared))
		for i, suggestion := range declared {
			out[i] = suggestion
		}
		return out
	}
}

func newRenderer(d *descriptor.Descriptor) answerrender.Renderer {
	return answerrender.NewRenderer(d, resolveForTest, suggestionsForTest(d))
}
