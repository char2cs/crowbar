package runner

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/usecases/chat/internal/shared/promptsigil"
	engineterminal "github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	engineagents "github.com/char2cs/crowbar/api/internal/engine/agents"
)

var errNotTypeable = errors.New("agent: type: the chat is not idle for typing")

func (rs *Runners) submitPromptTyped(
	ctx, park context.Context,
	chat domain.Chat,
	clientRequestID string,
	live engineagents.Runner,
	descriptor engineagents.Agent,
	text string,
) (domain.AgentPromptSubmission, bool, error) {
	screens, ok := rs.typeableRunner(live, descriptor)
	if !ok {
		return domain.AgentPromptSubmission{}, false, nil
	}
	restart, err := rs.selectionRequiresRestart(ctx, chat.ID, live, descriptor)
	if err != nil {
		return domain.AgentPromptSubmission{}, true, fmt.Errorf("agent: submit prompt: check selection restart: %w", err)
	}
	if restart {
		return domain.AgentPromptSubmission{}, false, nil
	}
	sigils, escape := descriptor.PromptLeadingSigils()
	dispatch, err := rs.rewritePromptTextForDispatch(chat.ID, promptsigil.Guard(sigils, escape, chat.ID, text))
	if err != nil {
		return domain.AgentPromptSubmission{}, true, fmt.Errorf("agent: submit prompt: materialize attachments: %w", err)
	}
	if !descriptor.CanType(dispatch) {
		return domain.AgentPromptSubmission{}, false, nil
	}
	in := typedPrompt{requestID: clientRequestID, text: text, dispatch: dispatch, live: live, descriptor: descriptor}
	var handled bool
	rs.live.inTurnOrder(chat.ID, func() {
		handled, err = rs.typeLocked(ctx, park, chat.ID, screens, in)
	})
	if !handled || err != nil {
		return domain.AgentPromptSubmission{}, handled, err
	}
	submission, err := rs.commitPromptSpawn(ctx, chat.ID, clientRequestID, live.ID)
	return submission, true, err
}

func (rs *Runners) typeableRunner(
	live engineagents.Runner, descriptor engineagents.Agent,
) (engineterminal.ScreenStateReader, bool) {
	if _, declared := descriptor.PromptType(); !declared || live.TerminalSession == "" {
		return nil, false
	}
	if _, viaAPI := rs.apiConns.get(live.ID); viaAPI {
		return nil, false
	}
	if _, attached := rs.attached.get(live.ID); attached {
		return nil, false
	}
	screens, ok := rs.term.(engineterminal.ScreenStateReader)
	return screens, ok
}

type typedPrompt struct {
	requestID, text, dispatch string
	live                      engineagents.Runner
	descriptor                engineagents.Agent
}

func (rs *Runners) typeLocked(
	ctx, park context.Context, chatID string, screens engineterminal.ScreenStateReader, in typedPrompt,
) (bool, error) {
	if current, ok := rs.live.unending(in.live.ID); !ok || current.CurrentChatID != chatID {
		return false, nil
	}
	if !composerReady(screens, in.live.TerminalSession, in.descriptor) {
		return false, nil
	}
	var write []byte
	note, err := rs.recordPrompt(ctx, chatID, in.requestID, in.text, in.dispatch, ledger.DeliveryType, in.live.ID,
		func(st ledger.State) error {
			var ok bool
			write, ok = in.descriptor.PromptTypeWrite(st.MoveNote() + in.dispatch)
			typing, _ := in.descriptor.PromptType()
			return requireTypeable(st, in.live.ID, ok, typing.AcceptsDuring)
		})
	if errors.Is(err, errNotTypeable) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	if note != "" {
		rs.agents.RecordInjection(in.live.ID, strings.TrimSpace(note))
	}
	if err := rs.term.Write(park, in.live.TerminalSession, write); err != nil {
		return true, rs.failPrompt(ctx, chatID, in.requestID, typeFailure(ctx, park, err))
	}
	return true, nil
}

func composerReady(screens engineterminal.ScreenStateReader, sessionID string, descriptor engineagents.Agent) bool {
	state, err := screens.ScreenState(sessionID)
	return err == nil && state.BracketedPaste &&
		descriptor.ComposerEmpty(engineagents.ComposerScreen{
			Text: state.Text, CursorRow: state.CursorRow, CursorCol: state.CursorCol, Faint: state.Faint,
		})
}

func requireTypeable(st ledger.State, carrier string, typeable bool, during []string) error {
	_, running := st.RunningTurn()
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	refused := running && !slices.Contains(during, engineagents.DuringTurn) ||
		compacting && !slices.Contains(during, engineagents.DuringCompaction)
	elsewhere := slices.ContainsFunc(st.PendingPrompts(), func(p ledger.Prompt) bool {
		return p.Delivery != ledger.DeliveryType || p.RunnerID != carrier
	})
	if !typeable || refused || moving || elsewhere {
		return errNotTypeable
	}
	return nil
}

func typeFailure(ctx, park context.Context, err error) error {
	if stopped := parkErr(park, err); errors.Is(stopped, ErrStopped) {
		return stopped
	}
	if errors.Is(err, engineterminal.ErrSessionNotFound) {
		return fmt.Errorf("agent: submit prompt: type: %w", ErrPromptSessionUnavailable)
	}
	return uncertainPromptOutcome(ctx, "type into the composer", err)
}
