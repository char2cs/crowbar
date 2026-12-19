package conversationfix

import (
	"context"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
)

const (
	freshWrapper  = "FRESH[{conversation}]"
	resumeWrapper = "RESUME[{conversation}]"
	AssembleChat  = "t1"
)

type FakeTurns struct {
	TurnSource []model.LedgerTurn
	Err        error
}

func (f FakeTurns) Turns(
	context.Context,
	string,
) (
	[]model.LedgerTurn,
	error,
) {
	return f.TurnSource, f.Err
}

type FakeStates struct {
	ClearedAt time.Time
	Err       error
}

func (f FakeStates) State(
	_ context.Context,
	threadID string,
) (
	st ledger.State,
	err error,
) {
	if f.Err != nil {
		return st, f.Err
	}
	st = ledger.State{ChatID: threadID}
	if f.ClearedAt.IsZero() {
		return st, nil
	}
	row, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: "p1", SessionID: "s1", Cause: ledger.CauseCleared,
	})
	if err != nil {
		return st, err
	}
	row.At = f.ClearedAt
	st.Apply(row)
	return st, nil
}

func TurnAt(
	second int,
	role string,
	text string,
) model.LedgerTurn {
	return model.LedgerTurn{Role: role, Text: text, At: time.Unix(int64(second), 0).UTC()}
}

func Numbered(
	n int,
) (
	turns []model.LedgerTurn,
) {
	for i := 1; i <= n; i++ {
		turns = append(turns, TurnAt(i, chat.TurnRoleAssistant, "turn-"+strconv.Itoa(i)))
	}
	return turns
}

func Assembler(
	threads *feedfix.FakeThreads,
	turns FakeTurns,
	states FakeStates,
) Assembled {
	briefing, windowing := conversation.NewAssembler(threads, turns, states, freshWrapper, resumeWrapper)
	return Assembled{Briefing: briefing, windowing: windowing}
}

type Assembled struct {
	conversation.Briefing
	windowing conversation.Windowing
}

func (a Assembled) Whole(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.windowing.Whole(ctx, threadID)
}

func (a Assembled) Since(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.windowing.Since(ctx, threadID, leftAt)
}

func KnownThread() *feedfix.FakeThreads {
	return &feedfix.FakeThreads{StubbedPresent: map[string]bool{AssembleChat: true}}
}

type AssembleFunc func(
	context.Context,
	Assembled,
	time.Time,
) (
	string,
	error,
)

func Fresh(
	ctx context.Context,
	a Assembled,
	_ time.Time,
) (
	string,
	error,
) {
	return a.AssembleFresh(ctx, AssembleChat)
}

func Resumed(
	ctx context.Context,
	a Assembled,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.AssembleResumed(ctx, AssembleChat, leftAt)
}
