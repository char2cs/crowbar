package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const leadDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello, notify: ready }
spawn:
  cmd: x
  interactive_required: true
events:
  prompt:
    fresh:
      - { call: open, capture: { session_id: id } }
    resume:
      - { call: reopen, send: { session: "{session_id}" } }
    action:
      - { call: submit, send: { session: "{session_id}", text: "{text}" } }
inject:
  - at: context
    prompt_lead: "<record>{context}</record>"
`

func sentApidriverText(
	t *testing.T,
	params string,
) string {
	t.Helper()
	var sent struct {
		Text string `json:"text"`
	}
	require.NoError(t, json.Unmarshal([]byte(params), &sent))
	return sent.Text
}

func TestApidriverDispatch_ANewSessionsFirstPromptCarriesTheContextLead(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "open", result: `{"id":"s1"}`},
		{method: "submit", result: `{}`},
		{method: "submit", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, leadDescriptorYAML), stdio, nil)
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"context": "the record\n"})
	require.NoError(t, err)

	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "one"})
	require.NoError(t, err)
	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "two"})
	require.NoError(t, err)

	assert.Equal(t, "<record>the record\n</record>\n\none", sentApidriverText(t, (*seen)[1]))
	assert.Equal(t, "two", sentApidriverText(t, (*seen)[2]), "the document rides one prompt only")
}

func TestApidriverInjectAt_APromptLeadMakesNoCallAndRidesTheNextPrompt(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "reopen", result: `{}`},
		{method: "submit", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, leadDescriptorYAML), stdio, nil)
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "s1", "context": "ignored"})
	require.NoError(t, err)

	require.NoError(t, drv.InjectAt(t.Context(), "context", map[string]string{"session_id": "s1", "context": "the gap"}))
	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "hello"})
	require.NoError(t, err)

	require.Len(t, *seen, 2, "the lead is not a call of its own")
	assert.Equal(t, "<record>the gap</record>\n\nhello", sentApidriverText(t, (*seen)[1]))
}

func TestApidriverDispatch_AResumedSessionCarriesNoLeadUnlessInjected(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "reopen", result: `{}`},
		{method: "submit", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, leadDescriptorYAML), stdio, nil)

	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "s1", "context": "the record", "text": "hello"})

	require.NoError(t, err)
	assert.Equal(t, "hello", sentApidriverText(t, (*seen)[1]))
}

func TestApidriverDispatch_ARefusedPromptKeepsTheLeadForTheNext(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "open", result: `{"id":"s1"}`},
		{method: "submit", errCode: 1, errMessage: "busy"},
		{method: "submit", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, leadDescriptorYAML), stdio, nil)
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"context": "the record"})
	require.NoError(t, err)

	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "one"})
	require.Error(t, err)
	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "again"})
	require.NoError(t, err)

	assert.Equal(t, "<record>the record</record>\n\nagain", sentApidriverText(t, (*seen)[2]))
}
