package answerrender_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func renderWith(
	t *testing.T,
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
	decision answer.Decision,
) string {
	t.Helper()
	out, err := answerrender.NewRenderer(d).RenderAnswer(canonical, raw, decision)
	require.NoError(t, err)
	return string(out)
}

func TestAnswerTemplate_AnswerEchoesTheToolInputWithThePicksMergedIn(t *testing.T) {
	out := renderWith(t, answering(), "permission", askUserQuestionPayload(), answer.Decision{
		Key:     "answer",
		Answers: map[string]any{"Which option do you prefer?": "Option A"},
	})

	var decoded struct {
		HookSpecificOutput struct {
			Decision struct {
				Behavior     string `json:"behavior"`
				UpdatedInput struct {
					Questions []map[string]any  `json:"questions"`
					Answers   map[string]string `json:"answers"`
				} `json:"updatedInput"`
			} `json:"decision"`
		} `json:"hookSpecificOutput"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &decoded))
	updated := decoded.HookSpecificOutput.Decision.UpdatedInput
	assert.Equal(t, "allow", decoded.HookSpecificOutput.Decision.Behavior)
	require.Len(t, updated.Questions, 1)
	assert.Equal(t, "Option A", updated.Answers["Which option do you prefer?"])
}

func TestAnswerTemplate_ToolInputCases(t *testing.T) {
	noToolInputPath := answering()
	noToolInputPath.Events["permission"] = func() descriptor.EventSpec {
		event := noToolInputPath.Events["permission"]
		event.Map = descriptor.FieldMap{"tool_name": descriptor.Paths("tool_name")}
		return event
	}()
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		raw  []byte
		want string
	}{
		{name: "unreadable payload still carries the picks", d: answering(), raw: []byte("not json"), want: `"answers":{"q":"a"}`},
		{name: "no declared tool_input path carries only the picks", d: noToolInputPath, raw: askUserQuestionPayload(), want: `"updatedInput":{"answers":{"q":"a"}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := renderWith(t, test.d, "permission", test.raw, answer.Decision{
				Key: "answer", Answers: map[string]any{"q": "a"},
			})

			assert.Contains(t, out, test.want)
		})
	}
}

func TestAnswerTemplate_ElicitationContent(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    string
	}{
		{name: "valid content passes through verbatim", content: []byte(`{"choice":"B","note":"kept verbatim"}`), want: `"content":{"choice":"B","note":"kept verbatim"}`},
		{name: "unusable content falls back to an empty object", content: []byte("{oops"), want: `"content":{}`},
		{name: "absent content falls back to an empty object", content: nil, want: `"content":{}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := renderWith(t, answering(), "elicitation", nil, answer.Decision{
				Key: "accept", Content: test.content,
			})

			assert.Contains(t, out, test.want)
		})
	}
}

func TestAnswerTemplate_APayloadCannotSmuggleItsOwnPlaceholder(t *testing.T) {
	payload, err := json.Marshal(map[string]any{
		"tool_name":  "Bash",
		"tool_input": map[string]any{"command": "echo {reason_json}"},
	})
	require.NoError(t, err)
	d := withReply(answering(), map[string]string{
		"answer": `{"input":{tool_input_json},"reason":{reason_json}}`,
	})

	out := renderWith(t, d, "permission", payload, answer.Decision{
		Key: "answer", Reason: "SMUGGLED", Answers: map[string]any{"q": "a"},
	})

	var decoded struct {
		Input struct {
			Command string `json:"command"`
		} `json:"input"`
		Reason string `json:"reason"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &decoded))
	assert.Equal(t, "echo {reason_json}", decoded.Input.Command)
	assert.Equal(t, "SMUGGLED", decoded.Reason)
}

func TestAnswerTemplate_AnUnencodableAnswerFallsBackToAnEmptyObject(t *testing.T) {
	d := withReply(answering(), map[string]string{
		"answer": `{"picks":{answers_json},"input":{tool_input_json}}`,
	})

	out := renderWith(t, d, "permission", nil, answer.Decision{
		Key: "answer", Answers: map[string]any{"q": make(chan int)},
	})

	assert.JSONEq(t, `{"picks":{},"input":{}}`, out)
}

func suggestingDescriptor() *descriptor.Descriptor {
	d := answering()
	event := d.Events["permission"]
	event.Map["suggestions"] = descriptor.Paths("permission_suggestions")
	event.Reply["suggestion"] = `{"hookSpecificOutput":{"hookEventName":"PermissionRequest",` +
		`"decision":{"behavior":"allow","updatedPermissions":{suggestions_json}}}}`
	event.Reply["first"] = `{"picked":{suggestion_json}}`
	d.Events["permission"] = event
	return d
}

const suggestionsPayload = `{"tool_name":"Write","permission_suggestions":[
	  {"type":"addDirectories","directories":["/p"],"destination":"session"},
	  {"type":"setMode","mode":"acceptEdits","destination":"session"}]}`

func TestAnswerTemplate_ASuggestionHandsBackTheGrantsPicked(t *testing.T) {
	out := renderWith(t, suggestingDescriptor(), "permission", []byte(suggestionsPayload),
		answer.Decision{Key: "suggestion", Picked: []string{choice.SuggestionOptionID(1)}})

	assert.JSONEq(t, `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow",`+
		`"updatedPermissions":[{"type":"setMode","mode":"acceptEdits","destination":"session"}]}}}`, out)
}

func TestAnswerTemplate_SuggestionPicks(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		raw    string
		picked []string
		want   string
	}{
		{name: "out of range pick is dropped", key: "suggestion", raw: suggestionsPayload, picked: []string{choice.SuggestionOptionID(9)}, want: `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow","updatedPermissions":[]}}}`},
		{name: "no pick renders null for the single form", key: "first", raw: suggestionsPayload, want: `{"picked":null}`},
		{name: "unreadable payload offers nothing", key: "suggestion", raw: "not json", picked: []string{choice.SuggestionOptionID(0)}, want: `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow","updatedPermissions":[]}}}`},
		{name: "first pick renders as the single form", key: "first", raw: suggestionsPayload, picked: []string{choice.SuggestionOptionID(0)}, want: `{"picked":{"type":"addDirectories","directories":["/p"],"destination":"session"}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := renderWith(t, suggestingDescriptor(), "permission", []byte(test.raw),
				answer.Decision{Key: test.key, Picked: test.picked})

			assert.JSONEq(t, test.want, out)
		})
	}
}
