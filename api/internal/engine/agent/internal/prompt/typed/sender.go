package typed

import (
	"context"
	"errors"
	"fmt"
	"strings"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/composer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/sigil"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Sender struct {
	deps Deps
}

func NewSender(
	deps Deps,
) *Sender {
	return &Sender{deps: deps}
}

func (s *Sender) Send(
	ctx context.Context,
	sending request.Request,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
) {
	if !s.typeable(sending) {
		return modelsubmission.Submission{}, false, nil
	}
	restart, err := s.deps.Restarter.Selection(ctx, sending.Record.ID, sending.Live, sending.Target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return modelsubmission.Submission{}, false, nil
	}
	dispatch, err := s.dispatch(sending)
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	if !composer.CanType(sending.Target.Descriptor, dispatch) {
		return modelsubmission.Submission{}, false, nil
	}
	s.deps.Order.InTurnOrder(sending.Record.ID, func() {
		handled, err = s.typeLocked(ctx, sending, dispatch)
	})
	if !handled || err != nil {
		return modelsubmission.Submission{}, handled, err
	}
	submission, err = s.deps.Carrier.Commit(ctx, sending.Record.ID, sending.ID, sending.Live.ID)
	return submission, true, err
}

func (s *Sender) typeable(
	sending request.Request,
) bool {
	_, declared := composer.Typing(sending.Target.Descriptor)
	if !declared || sending.Live.TerminalSession == "" {
		return false
	}
	return !s.deps.API.Connected(sending.Live.ID) && !s.deps.Attached.Attached(sending.Live.ID)
}

func (s *Sender) dispatch(
	sending request.Request,
) (
	string,
	error,
) {
	chars, escape := sigil.Leading(sending.Target.Descriptor)
	guarded := s.deps.Sigils.Guard(chars, escape, sending.Record.ID, sending.Text)
	dispatch, err := s.deps.Dispatcher.Dispatch(sending.Record.ID, guarded)
	if err != nil {
		return "", fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	return dispatch, nil
}

func (s *Sender) typeLocked(
	ctx context.Context,
	sending request.Request,
	dispatch string,
) (
	bool,
	error,
) {
	threadID := sending.Record.ID
	current, ok := s.deps.Runners.Unending(sending.Live.ID)
	foreign := !ok || current.CurrentChatID != threadID
	if foreign || !s.composerReady(sending) {
		return false, nil
	}
	var write []byte
	note, err := s.deps.Recorder.Record(ctx, entry.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text, Dispatch: dispatch,
		Delivery: transcript.LedgerDeliveryType, Carrier: sending.Live.ID,
		Admit: func(st transcript.AliasLedgerState) error {
			write, _ = composer.Write(sending.Target.Descriptor, st.MoveNote()+dispatch)
			return requireTypeable(st, sending, write)
		},
	})
	if errors.Is(err, refusal.ErrNotTypeable) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	if note != "" {
		s.deps.Injections.RecordInjection(sending.Live.ID, strings.TrimSpace(note))
	}
	if err := s.deps.Terminal.Write(ctx, sending.Live.TerminalSession, write); err != nil {
		return true, s.deps.Settler.Fail(ctx, threadID, sending.ID, s.failure(ctx, err))
	}
	return true, nil
}

func (s *Sender) composerReady(
	sending request.Request,
) bool {
	screen, err := s.deps.Screens.Screen(sending.Live.TerminalSession)
	return err == nil && screen.BracketedPaste && composer.Empty(sending.Target.Descriptor, screen)
}

func (s *Sender) failure(
	ctx context.Context,
	err error,
) error {
	if stopped := s.deps.Parks.Err(ctx, err); errors.Is(stopped, fault.ErrStopped) {
		return stopped
	}
	if errors.Is(err, port.ErrTerminalSessionNotFound) {
		return fmt.Errorf("prompt: send: type: %w", refusal.ErrSessionUnavailable)
	}
	return settle.Uncertain(ctx, "type into the composer", err)
}
