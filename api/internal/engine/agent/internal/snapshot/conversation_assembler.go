package snapshot

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ConversationAssembler struct {
	threads       port.ThreadPresence
	turns         TurnReader
	states        LedgerStates
	freshWrapper  string
	resumeWrapper string
}

func NewConversationAssembler(
	threads port.ThreadPresence,
	turns TurnReader,
	states LedgerStates,
	freshWrapper string,
	resumeWrapper string,
) *ConversationAssembler {
	return &ConversationAssembler{
		threads:       threads,
		turns:         turns,
		states:        states,
		freshWrapper:  freshWrapper,
		resumeWrapper: resumeWrapper,
	}
}

func (a *ConversationAssembler) AssembleFresh(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.Whole(ctx, threadID)
}

func (a *ConversationAssembler) AssembleResumed(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.Since(ctx, threadID, leftAt)
}

func (a *ConversationAssembler) Whole(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.assemble(ctx, threadID, a.freshWrapper, time.Time{}, firstUserAsk)
}

func (a *ConversationAssembler) Since(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.assemble(ctx, threadID, a.resumeWrapper, leftAt, noPin)
}

func (a *ConversationAssembler) Turns(
	ctx context.Context,
	threadID string,
) (
	[]model.LedgerTurn,
	error,
) {
	return a.turns.Turns(ctx, threadID)
}

func (a *ConversationAssembler) assemble(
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
		return "", fmt.Errorf("snapshot: assemble conversation: %s: %w", threadID, ErrThreadNotFound)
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

func (a *ConversationAssembler) render(
	ctx context.Context,
	threadID string,
	cut time.Time,
	policy pinPolicy,
) (
	string,
	error,
) {
	turns, err := a.turns.Turns(ctx, threadID)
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
	head, note, recent := handoffWindow(threadID, since, pin)
	return transcript.RenderTurns(head) + note + transcript.RenderTurns(recent), nil
}

func noPin([]model.LedgerTurn) int {
	return -1
}

func turnsAfter(
	turns []model.LedgerTurn,
	cut time.Time,
) (
	since []model.LedgerTurn,
) {
	for _, t := range turns {
		if t.At.After(cut) {
			since = append(since, t)
		}
	}
	return since
}

func firstUserAsk(
	turns []model.LedgerTurn,
) int {
	return slices.IndexFunc(turns, func(t model.LedgerTurn) bool {
		return t.Role == model.TurnRoleUser
	})
}
