package handoff_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
)

func TestHandoffWindowOfALongConversation(t *testing.T) {
	const total = 27
	ask := TurnAt(0, turn.RoleUser, "the ask")
	cases := []struct {
		name       string
		TurnSource []ledger.Turn
		via        AssembleFunc
		pinned     bool
		oldest     int
		omitted    int
		unchanged  bool
	}{
		{name: "fresh keeps only the most recent turns", TurnSource: Numbered(total), via: Fresh, oldest: 8, omitted: 7},
		{
			name: "fresh keeps the first user ask pinned", TurnSource: append([]ledger.Turn{ask}, Numbered(total-1)...), via: Fresh,
			pinned: true, oldest: 8, omitted: 7,
		},
		{
			name: "resumed does not pin", TurnSource: append([]ledger.Turn{ask}, Numbered(total-1)...),
			via: Resumed, oldest: 7, omitted: 7,
		},
		{name: "a conversation at the cap is unchanged", TurnSource: Numbered(20), via: Fresh, oldest: 1, unchanged: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := Assembler(KnownThread(), FakeTurns{TurnSource: c.TurnSource}, FakeStates{})

			got, err := c.via(t.Context(), a, time.Unix(-1, 0).UTC())

			require.NoError(t, err)
			assert.Equal(t, !c.unchanged, strings.Contains(got, `get_chat_log with chatId="t1"`))
			assert.Equal(t, c.pinned, strings.Contains(got, "user: the ask"))
			assert.NotContains(t, got, fmt.Sprintf("assistant: turn-%d\n", c.oldest-1))
			assert.Contains(t, got, fmt.Sprintf("assistant: turn-%d\n", c.oldest))
			assert.Equal(t, !c.unchanged, strings.Contains(got, fmt.Sprintf("[%d earlier turns are omitted", c.omitted)))
		})
	}
}

type FakeTurns struct {
	TurnSource []modelledger.Turn
	Err        error
}

func (f FakeTurns) Turns(
	context.Context,
	string,
) (
	[]modelledger.Turn,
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
	st modelledger.State,
	err error,
) {
	if f.Err != nil {
		return st, f.Err
	}
	st = modelledger.State{ChatID: threadID}
	if f.ClearedAt.IsZero() {
		return st, nil
	}
	row, err := modelledger.NewRow(modelledger.KindSessionBound, "", "", session.Bound{
		Provider: "p1", SessionID: "s1", Cause: runner.CauseCleared,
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
) modelledger.Turn {
	return modelledger.Turn{Role: role, Text: text, At: time.Unix(int64(second), 0).UTC()}
}

func Numbered(
	n int,
) (
	turns []modelledger.Turn,
) {
	for i := 1; i <= n; i++ {
		turns = append(turns, TurnAt(i, chat.TurnRoleAssistant, "turn-"+strconv.Itoa(i)))
	}
	return turns
}

func Assembler(
	threads *FakeThreads,
	turns FakeTurns,
	states FakeStates,
) Assembled {
	briefing, windowing := conversation.NewAssembler(threads, turns, states, freshWrapper, resumeWrapper)
	return Assembled{Briefing: briefing, windowing: windowing}
}

func KnownThread() *FakeThreads {
	return &FakeThreads{StubbedPresent: map[string]bool{AssembleChat: true}}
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

type FakeThreads struct {
	StubbedPresent map[string]bool
	Err            error
	Absent         int
	calls          int
	mu             sync.Mutex
}

func (f *FakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.Err != nil {
		return false, f.Err
	}
	if f.Absent > 0 && f.calls > f.Absent {
		return false, nil
	}
	return f.StubbedPresent[threadID], nil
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
