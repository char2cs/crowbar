package conversation

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type assembler struct {
	threads       port.ThreadPresence
	turnSource    TurnReader
	states        LedgerStates
	freshWrapper  string
	resumeWrapper string
}

func NewAssembler(
	threads port.ThreadPresence,
	turns TurnReader,
	states LedgerStates,
	freshWrapper string,
	resumeWrapper string,
) (
	Briefing,
	Windowing,
) {
	impl := &assembler{
		threads:       threads,
		turnSource:    turns,
		states:        states,
		freshWrapper:  freshWrapper,
		resumeWrapper: resumeWrapper,
	}
	return impl, impl
}

func (a *assembler) AssembleFresh(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.Whole(ctx, threadID)
}

func (a *assembler) AssembleResumed(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.Since(ctx, threadID, leftAt)
}

func (a *assembler) Whole(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.assemble(ctx, threadID, a.freshWrapper, time.Time{}, firstUserAsk)
}

func (a *assembler) Since(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.assemble(ctx, threadID, a.resumeWrapper, leftAt, noPin)
}

func (a *assembler) Turns(
	ctx context.Context,
	threadID string,
) (
	[]ledger.Turn,
	error,
) {
	return a.turnSource.Turns(ctx, threadID)
}

func (a *assembler) assemble(
	ctx context.Context,
	threadID string,
	wrapper string,
	cut time.Time,
	pin pinPolicy,
) (
	string,
	error,
) {
	present, err := a.threads.Present(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("snapshot: assemble conversation: thread: %w", err)
	}
	if !present {
		return "", fmt.Errorf("snapshot: assemble conversation: %s: %w", threadID, frame.ErrThreadNotFound)
	}
	blob, err := a.render(ctx, threadID, cut, pin)
	if err != nil {
		return "", fmt.Errorf("snapshot: assemble conversation: %w", err)
	}
	if blob == "" {
		return "", nil
	}
	return strings.ReplaceAll(wrapper, "{conversation}", blob), nil
}

func (a *assembler) render(
	ctx context.Context,
	threadID string,
	cut time.Time,
	policy pinPolicy,
) (
	string,
	error,
) {
	turns, err := a.turnSource.Turns(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	st, err := a.states.State(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("render: state: %w", err)
	}
	if cleared := st.ClearedAt(); cleared.After(cut) {
		cut = cleared
	}
	since := turnsAfter(turns, cut)
	pin := policy(since)
	head, note, recent := handoff.Window(threadID, since, pin)
	return chatlog.RenderTurns(head) + note + chatlog.RenderTurns(recent), nil
}

func noPin([]ledger.Turn) int {
	return -1
}

func turnsAfter(
	turns []ledger.Turn,
	cut time.Time,
) (
	since []ledger.Turn,
) {
	for _, t := range turns {
		if t.At.After(cut) {
			since = append(since, t)
		}
	}
	return since
}

func firstUserAsk(
	turns []ledger.Turn,
) int {
	return slices.IndexFunc(turns, func(t ledger.Turn) bool {
		return t.Role == turn.RoleUser
	})
}
