package transcript_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func recordedRows(
	t *testing.T,
	name string,
) (
	rows []modelledger.Row,
) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "live3", name))
	require.NoError(t, err)
	for line := range strings.Lines(string(raw)) {
		_, frame, _ := strings.Cut(line, " ")
		var f recordedFrame
		if json.Unmarshal([]byte(frame), &f) == nil && f.Type == "row" {
			rows = append(rows, f.Row)
		}
	}
	return rows
}

type recordedFrame struct {
	Type string          `json:"type"`
	Row  modelledger.Row `json:"row"`
}

func replay(
	t *testing.T,
	recorded []modelledger.Row,
) (
	out []modelledger.Row,
) {
	t.Helper()
	c := mapfix.NewChatRows(t)
	var spoken []modelledger.Row
	for _, r := range recorded {
		var decided []modelledger.Row
		decided, spoken = replayRow(t, c, r, spoken)
		out = append(out, decided...)
	}
	return out
}

func replayRow(
	t *testing.T,
	c *mapfix.ChatRows,
	r modelledger.Row,
	spoken []modelledger.Row,
) (
	decided []modelledger.Row,
	rest []modelledger.Row,
) {
	t.Helper()
	turn, _ := c.St.LastTurn()
	text, _ := modelledger.DecodeBody[ledger.AssistantText](r)
	end, _ := modelledger.DecodeBody[ledger.TurnEnded](r)
	whole := r.Kind == ledger.KindAssistantText && text.Index == ledger.IndexComplete
	switch {
	case whole && text.Phase != "":
		return replayEvent(t, c, canonical.Event{Kind: canonical.HookMessageComplete, Complete: &canonical.MessageComplete{
			TurnID: turn.ProviderTurnID, MessageID: text.MessageID, Text: text.Text, Phase: text.Phase,
		}}, row.Source{RunnerID: turn.RunnerID}), nil
	case r.Kind == ledger.KindReasoning || whole:
		return nil, append(spoken, r)
	case r.Kind == modelledger.KindTurnEnded && (end.Reason == "" || end.Reason == ledger.ReasonProviderIdle):
		ev, src := recordedEnd(t, c.St, r.TurnID, end, spoken)
		return replayEvent(t, c, ev, src), nil
	}
	c.Commit(append(spoken, r)...)
	return append(spoken, r), nil
}

func replayEvent(
	t *testing.T,
	c *mapfix.ChatRows,
	ev canonical.Event,
	src row.Source,
) (
	rows []modelledger.Row,
) {
	t.Helper()
	rows, _, err := transcript.Map(c.St, ev, src, payload.Refs{})
	require.NoError(t, err)
	c.Commit(rows...)
	return rows
}

func recordedEnd(
	t *testing.T,
	st modelledger.State,
	turnID string,
	end ledger.TurnEnded,
	spoken []modelledger.Row,
) (
	ev canonical.Event,
	src row.Source,
) {
	t.Helper()
	turn, _ := st.LastTurn()
	last, _ := st.LastMessage(turnID)
	status := map[string]string{"done": "completed", "interrupted": "interrupted"}[end.Status]
	ev = canonical.Event{Kind: canonical.HookTurnStop, TurnID: turn.ProviderTurnID, Effort: end.Effort, TurnStatus: status}
	if end.Reason == ledger.ReasonProviderIdle {
		ev = canonical.Event{Kind: canonical.HookIdle}
	}
	src = row.Source{RunnerID: end.RunnerID}
	for _, r := range spoken {
		text := mapfix.BodyOf[ledger.AssistantText](t, r)
		switch {
		case r.Kind == ledger.KindReasoning:
			src.Live.Reasoning = append(src.Live.Reasoning, delta.RowDraftText{TurnID: turnID, Text: text.Text})
		case text.MessageID == last || text.MessageID == ledger.ReplyID(turnID):
			ev.Message = text.Text
		default:
			src.Live.Answers = append(src.Live.Answers, delta.RowDraftText{TurnID: turnID, ID: text.MessageID, Text: text.Text})
		}
	}
	return ev, src
}

func TestMap_ARecordedRunClosesEachTurnOnceAndSaysEachMessageOnce(
	t *testing.T,
) {
	for _, feed := range []string{"feed-codex-pre-unix.txt", "feed-claude1.txt"} {
		t.Run(feed, func(
			t *testing.T,
		) {
			assertRecordedRun(t, recordedRows(t, feed))
		})
	}
}

type runCounts struct {
	ends   map[string]int
	wholes map[string]int
	said   map[string]struct{}
}

func countRun(
	rows []modelledger.Row,
) (
	counts runCounts,
) {
	counts = runCounts{ends: map[string]int{}, wholes: map[string]int{}, said: map[string]struct{}{}}
	for _, r := range rows {
		text, _ := modelledger.DecodeBody[ledger.AssistantText](r)
		if r.Kind == modelledger.KindTurnEnded || r.Kind == modelledger.KindTurnFailed {
			counts.ends[r.TurnID]++
		}
		if r.Kind == ledger.KindAssistantText && text.Index == ledger.IndexComplete {
			counts.wholes[text.MessageID]++
			counts.said[text.Text] = struct{}{}
		}
	}
	return counts
}

func assertRecordedRun(
	t *testing.T,
	recorded []modelledger.Row,
) {
	t.Helper()
	replayed, original := countRun(replay(t, recorded)), countRun(recorded)
	require.NotEmpty(t, replayed.ends)
	for turnID, n := range replayed.ends {
		assert.Equal(t, 1, n, "turn %s closes once", turnID)
	}
	assert.Len(t, replayed.wholes, len(original.wholes), "every message is kept")
	for messageID, n := range replayed.wholes {
		assert.Equal(t, 1, n, "message %s is recorded whole once", messageID)
	}
	assert.Equal(t, original.said, replayed.said, "every text said is kept")
}
