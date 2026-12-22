package convert_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerplan "github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func fold(res output.Result) ledger.State { return ledger.Fold(res.Rows[0].ChatID, res.Rows) }

func bodies[B any](
	t *testing.T,
	res output.Result,
	kind ledgerrow.Kind,
) (
	out []B,
) {
	t.Helper()
	for _, r := range fixture.RowsOf(res, kind) {
		out = append(out, fixture.Body[B](t, r))
	}
	return out
}

func TestConvertChat_IsDeterministic(t *testing.T) {
	for _, in := range []legacychat.Chat{fixture.ChatA(), fixture.ChatB()} {
		first, second := fixture.Convert(t, in, fixture.Nobody), fixture.Convert(t, in, fixture.Nobody)

		assert.True(t, reflect.DeepEqual(first, second), in.ChatID)
	}
	assert.Equal(t, convert.TurnID("chat-a", "req-1"), fixture.RowsOf(fixture.Convert(t, fixture.ChatA(), fixture.Nobody), ledgerrow.KindTurnStarted)[0].TurnID,
		"a turn's id derives from its chat and legacy id alone")
}

func convertedByVersion(version int) string {
	return map[int]string{
		2: "b0f1aac332a62331031fb2d760353eea45ed5714e5a88de5c5b85243727f0bb7",
		3: "4c6559e36a2f6ddbdf4fc0cd4fb90348b489f74879731102cc5ef474e5113a29",
		4: "04fce162792b6a427ac30d503b62e9a4836bf4b6212b75eeef2bf54e9de1c6f2",
		5: "62494e5a9e60706b85a267732f1bed15522aacf84453aef24c084b9ebd205f17",
		6: "5650bc629f355686af0f895618392ea14b80d93ced96aed65ff11c49c7cadd97",
	}[version]
}

func TestConvertChat_AChangedConversionRaisesTheConverterVersion(t *testing.T) {
	damaged := fixture.ChatA()
	damaged.Unreadable = []string{"agent_turns u-9: seq \"x\": not an integer"}
	damaged.Tools[0].Locations, damaged.Subagents[0].Messages, damaged.Turns[1].Plan = "{", "{", "{"
	damaged.Choices[0].Options, damaged.Choices[0].AnsweredOptionIDs = "{", "{"
	damaged.Turns = append(damaged.Turns, turn.Turn{ID: "x-1", ChatID: "chat-a", Role: "robot", StartedAt: fixture.At(10, 50, 0)})
	damaged.Interruptions = append(damaged.Interruptions, turn.Interruption{ID: "i-9", ChatID: "chat-a", Kind: "weather"})
	damaged.Prompts = append(damaged.Prompts, dialogue.Prompt{RequestID: "req-q", State: "queued"}, dialogue.Prompt{RequestID: "u-2", State: "accepted"})
	damaged.Conversations = append(damaged.Conversations, dialogue.Conversation{ChatID: "chat-a", ProviderID: "claude", FirstSeenAt: fixture.At(10, 55, 0)})
	sum := sha256.New()
	for _, in := range []legacychat.Chat{fixture.ChatA(), fixture.ChatB(), damaged} {
		raw, err := json.Marshal(fixture.Convert(t, in, fixture.Nobody))
		require.NoError(t, err)
		sum.Write(raw)
	}
	_, err := convert.Chat(legacychat.Chat{ChatID: "chat-z", Unreadable: []string{"prompt bad.json: unreadable"}}, fixture.Nobody)
	sum.Write([]byte(err.Error()))

	assert.Equal(t, convertedByVersion(plan.ConverterVersion), hex.EncodeToString(sum.Sum(nil)))
}

func TestConvertChat_FoldsToARestingChat(t *testing.T) {
	for _, in := range []legacychat.Chat{fixture.ChatA(), fixture.ChatB()} {
		res := fixture.Convert(t, in, fixture.Nobody)
		st := foldChecked(t, in.ChatID, res)

		assert.False(t, st.HasOpenWork(), in.ChatID)
		assert.NoError(t, convert.AtRest(st, nil))
	}
}

func foldChecked(
	t *testing.T,
	chatID string,
	res output.Result,
) (
	st ledger.State,
) {
	t.Helper()
	st = ledger.State{ChatID: chatID}
	for i, r := range res.Rows {
		assert.Equal(t, int64(i+1), r.Seq)
		assert.Equal(t, chatID, r.ChatID)
		require.NoError(t, ledger.Check(r))
		assert.True(t, i == 0 || !r.At.Before(res.Rows[i-1].At), "rows are in time order")
		st.Apply(r)
	}
	return st
}

func TestConvertChat_TurnsBecomePromptTextAndAnEnd(t *testing.T) {
	res := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)

	messages := bodies[prompt.UserMessage](t, res, ledgerrow.KindUserMessage)
	require.GreaterOrEqual(t, len(messages), 3)
	assert.Equal(t, prompt.UserMessage{RequestID: "req-1", Text: "first prompt", Origin: prompt.OriginCrowbar}, messages[0],
		"a prompt the journal holds is Crowbar's")
	assert.Equal(t, prompt.UserMessage{Text: "typed in the CLI", Origin: prompt.OriginProvider}, messages[1])
	assert.Equal(t, "req-1", bodies[ledgerturn.Started](t, res, ledgerrow.KindTurnStarted)[0].RequestID, "its turn delivers it")
	texts := bodies[message.AssistantText](t, res, ledgerrow.KindAssistantText)
	assert.Equal(t, message.AssistantText{MessageID: "msg-1", Index: message.IndexComplete, Final: true, Text: "first answer"}, texts[0])
	ends := bodies[ledgerturn.Ended](t, res, ledgerrow.KindTurnEnded)
	assert.Equal(t, ledgerturn.Ended{Status: "done", RunnerID: "run-1", Effort: "high"}, ends[0])
	assert.Equal(t, []ledgerplan.Item{{Text: "look", Status: "completed"}}, fold(res).Plan(), "the plan is the turn's own")
}

func TestConvertChat_AReplyWithNoEndIsInterrupted(t *testing.T) {
	in := fixture.ChatA()
	in.Turns[3].EndedAt = nil

	res := fixture.Convert(t, in, fixture.Nobody)

	ends := bodies[ledgerturn.Ended](t, res, ledgerrow.KindTurnEnded)
	assert.Equal(t, ledgerturn.Ended{Status: "interrupted", Reason: prompt.ReasonDaemonRestart, RunnerID: "run-1"}, ends[1])
	assert.NoError(t, convert.AtRest(fold(res), nil))
}
