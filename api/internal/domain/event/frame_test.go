package event_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFrame_EveryTypeMarshalsAsTheGoldenFile(t *testing.T) {
	refused := problem.Problem{Code: problem.InvalidArgument, Message: "stream: unknown scope kind \"nope\""}
	frames := []event.Frame{
		event.Ready("e1"),
		{T: event.FrameEntity, Scope: "projects", Kind: string(event.KindOperation), ID: "op1", V: 7, Data: json.RawMessage(`{"id":"op1"}`)},
		{T: event.FrameEntity, Scope: "projects", Kind: string(event.KindOperation), ID: "op1", V: 8, Gone: true},
		event.Synced("projects"),
		{T: event.FrameEntity, Scope: "ws:w1", Kind: string(event.KindReviewThread), ID: "th1", V: 9, Data: json.RawMessage(`{"id":"th1"}`)},
		{T: event.FrameSignal, Scope: "git:w1", Kind: "file_change", Data: json.RawMessage(`{"branch":"main"}`)},
		event.Closed("nope:x", event.ReasonRefused, &refused),
		event.Closed("projects", event.ReasonResync, nil),
		event.Errored(problem.Problem{Code: problem.InvalidArgument, Message: "stream: unknown op \"gossip\""}),
		{T: event.FrameRow, Scope: "chat:c1", Row: &ledger.Row{
			ChatID: "c1", Seq: 3, Kind: ledger.KindUserMessage, TurnID: "t1",
			At: time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC), Body: json.RawMessage(`{"text":"hi"}`),
		}},
		{T: event.FrameSynced, Scope: "chat:c1", Seq: 3},
		{T: event.FrameDelta, Scope: "chat:c1", Delta: &ledger.FeedDelta{ID: "m1", TurnID: "t1", Stream: "answer", N: 1, Text: "he"}},
		{T: event.FrameClosed, Scope: "chat:c1", Reason: event.ReasonResync, Seq: 2},
		event.Closed("chat:c1", event.ReasonDeleted, nil),
		{T: event.FrameEntity, Scope: "projects", Kind: string(event.KindPresence), ID: "c1", V: 10, Data: json.RawMessage(`{"viewers":2}`)},
		{T: event.FrameEntity, Scope: "projects", Kind: string(event.KindPresence), ID: "c1", V: 11, Gone: true},
	}
	got, err := json.MarshalIndent(frames, "", "  ")
	require.NoError(t, err)

	want, err := os.ReadFile("testdata/frames.json")
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}
