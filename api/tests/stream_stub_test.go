//go:build integration

package tests

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/tests/kit"
)

const streamStubProviderDescriptorYAML = `id: streamstub
events:
  session_start:
    in: session_start
    map:
      session_id: session_id
  user_prompt:
    in: user_prompt
    map:
      message: prompt
  turn_stop:
    in: turn_stop
    map:
      session_id: session_id
      message: last_assistant_message
  message_delta:
    in: message_delta
    map:
      session_id: session_id
      turn_id:    turn_id
      message_id: message_id
      index:      index
      final:      final
      text:       delta
  turn_failed:
    in: turn_failed
    map:
      session_id: session_id
      reason:     error
      detail:     error_details
      message:    last_assistant_message
  tool_pre:
    in: tool_pre
    map:
      session_id:  session_id
      tool_id:     tool_use_id
      tool_name:   tool_name
      tool_target: tool_input.command
  tool_post:
    in: tool_post
    map:
      session_id:  session_id
      tool_id:     tool_use_id
      tool_name:   tool_name
runtime:
  transport: hooks
  hooks:
    format: json
`

const quietStubProviderDescriptorYAML = `id: quietstub
events:
  session_start:
    in: session_start
    map:
      session_id: session_id
  user_prompt:
    in: user_prompt
    map:
      message: prompt
  turn_stop:
    in: turn_stop
    map:
      session_id: session_id
      message: last_assistant_message
  tool_pre:
    in: tool_pre
    map:
      session_id:  session_id
      tool_id:     tool_use_id
      tool_name:   tool_name
      tool_target: tool_input.command
  tool_post:
    in: tool_post
    map:
      session_id:  session_id
      tool_id:     tool_use_id
      tool_name:   tool_name
runtime:
  transport: hooks
  hooks:
    format: json
`

func createStubChat(t *testing.T, h *harness, imported importedRepo, provider string) (chatID, runnerID string) {
	t.Helper()
	chatID = createChat(t, h, imported, provider)
	return chatID, startChat(t, h, repoBase(imported), chatID)
}

type recordedMessage = kit.Message

func readRecordedMessages(t *testing.T, h *harness, _ importedRepo, chatID string) []recordedMessage {
	t.Helper()
	return kit.Said(ledgerRows(t, h, chatID))
}

func assistantTexts(messages []recordedMessage) []string {
	out := []string{}
	for _, m := range messages {
		if m.Role == "assistant" {
			out = append(out, m.Text)
		}
	}
	return out
}

func delta(messageID string, index int, final bool, text string) string {
	return fmt.Sprintf(
		`{"session_id":"sess-1","turn_id":"turn-1","message_id":%q,"index":%d,"final":%t,"delta":%q}`,
		messageID, index, final, text,
	)
}
