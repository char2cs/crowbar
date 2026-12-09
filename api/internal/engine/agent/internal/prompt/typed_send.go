package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) sendTyped(
	ctx context.Context,
	park context.Context,
	sending request,
) (
	submission domain.AgentPromptSubmission,
	handled bool,
	err error,
) {
	if !p.typeable(sending) {
		return domain.AgentPromptSubmission{}, false, nil
	}
	restart, err := p.selectionRestarts(ctx, sending.record.ID, sending.live, sending.target.Descriptor)
	if err != nil {
		return domain.AgentPromptSubmission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return domain.AgentPromptSubmission{}, false, nil
	}
	dispatch, err := p.typedDispatch(sending)
	if err != nil {
		return domain.AgentPromptSubmission{}, true, err
	}
	if !canType(sending.target.Descriptor, dispatch) {
		return domain.AgentPromptSubmission{}, false, nil
	}
	p.deps.Order.InTurnOrder(sending.record.ID, func() {
		handled, err = p.typeLocked(ctx, park, sending, dispatch)
	})
	if !handled || err != nil {
		return domain.AgentPromptSubmission{}, handled, err
	}
	submission, err = p.commitSpawn(ctx, sending.record.ID, sending.id, sending.live.ID)
	return submission, true, err
}

func (p *Prompt) typeable(
	sending request,
) bool {
	_, declared := promptType(sending.target.Descriptor)
	if !declared || sending.live.TerminalSession == "" {
		return false
	}
	return !p.deps.API.Connected(sending.live.ID) && !p.deps.Attached.Attached(sending.live.ID)
}

func (p *Prompt) typedDispatch(
	sending request,
) (
	string,
	error,
) {
	chars, escape := leadingSigils(sending.target.Descriptor)
	guarded := p.deps.Sigils.Guard(chars, escape, sending.record.ID, sending.text)
	dispatch, err := p.dispatchText(sending.record.ID, guarded)
	if err != nil {
		return "", fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	return dispatch, nil
}

func leadingSigils(
	d *descriptor.Descriptor,
) (
	chars []string,
	escape string,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.LeadingSigils == nil {
		return nil, ""
	}
	return submit.LeadingSigils.Chars, submit.LeadingSigils.Escape
}

func (p *Prompt) typeLocked(
	ctx context.Context,
	park context.Context,
	sending request,
	dispatch string,
) (
	bool,
	error,
) {
	threadID := sending.record.ID
	current, ok := p.deps.Runners.Unending(sending.live.ID)
	if !ok || current.CurrentChatID != threadID || !p.composerReady(sending) {
		return false, nil
	}
	var write []byte
	note, err := p.record(ctx, Entry{
		ThreadID: threadID, RequestID: sending.id, Text: sending.text, Dispatch: dispatch,
		Delivery: ledger.DeliveryType, Carrier: sending.live.ID,
		Admit: func(st ledger.State) error {
			var typeable bool
			write, typeable = typeWrite(sending.target.Descriptor, st.MoveNote()+dispatch)
			return requireTypeable(st, sending, typeable)
		},
	})
	if errors.Is(err, ErrNotTypeable) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	if note != "" {
		p.deps.Injections.RecordInjection(sending.live.ID, strings.TrimSpace(note))
	}
	if err := p.deps.Terminal.Write(park, sending.live.TerminalSession, write); err != nil {
		return true, p.fail(ctx, threadID, sending.id, p.typeFailure(ctx, park, err))
	}
	return true, nil
}

func (p *Prompt) composerReady(
	sending request,
) bool {
	screen, err := p.deps.Screens.Screen(sending.live.TerminalSession)
	return err == nil && screen.BracketedPaste && composerEmpty(sending.target.Descriptor, screen)
}

func (p *Prompt) typeFailure(
	ctx context.Context,
	park context.Context,
	err error,
) error {
	if stopped := p.deps.Parks.Err(park, err); errors.Is(stopped, thread.ErrStopped) {
		return stopped
	}
	if errors.Is(err, terminal.ErrSessionNotFound) {
		return fmt.Errorf("prompt: send: type: %w", ErrSessionUnavailable)
	}
	return uncertainOutcome(ctx, "type into the composer", err)
}
