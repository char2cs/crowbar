package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (p *Prompt) sendTyped(
	ctx context.Context,
	sending request,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
) {
	if !p.typeable(sending) {
		return modelsubmission.Submission{}, false, nil
	}
	restart, err := p.selectionRestarts(ctx, sending.record.ID, sending.live, sending.target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return modelsubmission.Submission{}, false, nil
	}
	dispatch, err := p.typedDispatch(sending)
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	if !canType(sending.target.Descriptor, dispatch) {
		return modelsubmission.Submission{}, false, nil
	}
	p.deps.Order.InTurnOrder(sending.record.ID, func() {
		handled, err = p.typeLocked(ctx, sending, dispatch)
	})
	if !handled || err != nil {
		return modelsubmission.Submission{}, handled, err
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
	d *mapping.AliasDescriptor,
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
	sending request,
	dispatch string,
) (
	bool,
	error,
) {
	threadID := sending.record.ID
	current, ok := p.deps.Runners.Unending(sending.live.ID)
	foreign := !ok || current.CurrentChatID != threadID
	if foreign || !p.composerReady(sending) {
		return false, nil
	}
	var write []byte
	note, err := p.record(ctx, Entry{
		ThreadID: threadID, RequestID: sending.id, Text: sending.text, Dispatch: dispatch,
		Delivery: transcript.LedgerDeliveryType, Carrier: sending.live.ID,
		Admit: func(st transcript.AliasLedgerState) error {
			write, _ = typeWrite(sending.target.Descriptor, st.MoveNote()+dispatch)
			return requireTypeable(st, sending, write)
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
	if err := p.deps.Terminal.Write(ctx, sending.live.TerminalSession, write); err != nil {
		return true, p.fail(ctx, threadID, sending.id, p.typeFailure(ctx, err))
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
	err error,
) error {
	if stopped := p.deps.Parks.Err(ctx, err); errors.Is(stopped, fault.ErrStopped) {
		return stopped
	}
	if errors.Is(err, port.ErrTerminalSessionNotFound) {
		return fmt.Errorf("prompt: send: type: %w", ErrSessionUnavailable)
	}
	return uncertainOutcome(ctx, "type into the composer", err)
}
