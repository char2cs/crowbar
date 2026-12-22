package wire_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFrame_EveryTypeMarshalsAsTheGoldenFile(t *testing.T) {
	refused := problem.Problem{Code: problem.InvalidArgument, Message: "stream: unknown scope kind \"nope\""}
	frames := []wire.Frame{
		wire.Ready("e1"),
		{T: wire.FrameEntity, Scope: "projects", Kind: string(wire.KindOperation), ID: "op1", V: 7, Data: json.RawMessage(`{"id":"op1"}`)},
		{T: wire.FrameEntity, Scope: "projects", Kind: string(wire.KindOperation), ID: "op1", V: 8, Gone: true},
		wire.Synced("projects"),
		{T: wire.FrameEntity, Scope: "ws:w1", Kind: string(wire.KindReviewThread), ID: "th1", V: 9, Data: json.RawMessage(`{"id":"th1"}`)},
		{T: wire.FrameSignal, Scope: "git:w1", Kind: "file_change", Data: json.RawMessage(`{"branch":"main"}`)},
		wire.Closed("nope:x", wire.ReasonRefused, &refused),
		wire.Closed("projects", wire.ReasonResync, nil),
		wire.Errored(problem.Problem{Code: problem.InvalidArgument, Message: "stream: unknown op \"gossip\""}),
		{T: wire.FrameRow, Scope: "chat:c1", Row: &row.Row{
			ChatID: "c1", Seq: 3, Kind: row.KindUserMessage, TurnID: "t1",
			At: time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC), Body: json.RawMessage(`{"text":"hi"}`),
		}},
		{T: wire.FrameSynced, Scope: "chat:c1", Seq: 3},
		{T: wire.FrameDelta, Scope: "chat:c1", Delta: &ledger.Delta{ID: "m1", TurnID: "t1", Stream: "answer", N: 1, Text: "he"}},
		{T: wire.FrameClosed, Scope: "chat:c1", Reason: wire.ReasonResync, Seq: 2},
		wire.Closed("chat:c1", wire.ReasonDeleted, nil),
		{T: wire.FrameEntity, Scope: "projects", Kind: string(wire.KindPresence), ID: "c1", V: 10, Data: json.RawMessage(`{"viewers":2}`)},
		{T: wire.FrameEntity, Scope: "projects", Kind: string(wire.KindPresence), ID: "c1", V: 11, Gone: true},
	}
	got, err := json.MarshalIndent(frames, "", "  ")
	require.NoError(t, err)

	want, err := os.ReadFile("testdata/frames.json")
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}
