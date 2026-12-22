package typed

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/sigil"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type typist struct {
	deps Deps
}

func NewSender(
	deps Deps,
) Sender {
	return &typist{deps: deps}
}

func (s *typist) Send(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	sent submission.Submission,
	handled bool,
	err error,
) {
	if !s.typeable(sending) {
		return submission.Submission{}, false, nil
	}
	restart, err := s.deps.Selection(ctx, sending.Record.ID, sending.Live, sending.Target.Descriptor)
	if err != nil {
		return submission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return submission.Submission{}, false, nil
	}
	dispatch, err := s.dispatch(sending)
	if err != nil {
		return submission.Submission{}, true, err
	}
	if !composer.CanType(sending.Target.Descriptor, dispatch) {
		return submission.Submission{}, false, nil
	}
	s.deps.InTurnOrder(sending.Record.ID, func() {
		handled, err = s.typeLocked(ctx, sending, dispatch)
	})
	if !handled || err != nil {
		return submission.Submission{}, handled, err
	}
	sent, err = s.deps.Commit(ctx, sending.Record.ID, sending.ID, sending.Live.ID)
	return sent, true, err
}

func (s *typist) typeable(
	sending submission.Request[*mapping.AliasDescriptor],
) bool {
	_, declared := composer.Typing(sending.Target.Descriptor)
	if !declared || sending.Live.TerminalSession == "" {
		return false
	}
	return !s.deps.Connected(sending.Live.ID) && !s.deps.Attached(sending.Live.ID)
}

func (s *typist) dispatch(
	sending submission.Request[*mapping.AliasDescriptor],
) (
	string,
	error,
) {
	chars, escape := sigil.Leading(sending.Target.Descriptor)
	guarded := s.deps.GuardSigils(chars, escape, sending.Record.ID, sending.Text)
	dispatch, err := s.deps.Dispatch(sending.Record.ID, guarded)
	if err != nil {
		return "", fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	return dispatch, nil
}

func (s *typist) typeLocked(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
	dispatch string,
) (
	bool,
	error,
) {
	threadID := sending.Record.ID
	current, ok := s.deps.Unending(sending.Live.ID)
	foreign := !ok || current.CurrentChatID != threadID
	if foreign || !s.composerReady(sending) {
		return false, nil
	}
	var write []byte
	note, err := s.deps.Record(ctx, ledger.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text, Dispatch: dispatch,
		Delivery: prompt.DeliveryType, Carrier: sending.Live.ID,
		Admit: func(st ledger.State) error {
			write, _ = composer.Write(sending.Target.Descriptor, st.MoveNote()+dispatch)
			return requireTypeable(st, sending, write)
		},
	})
	if errors.Is(err, submission.ErrNotTypeable) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	if note != "" {
		s.deps.RecordInjection(sending.Live.ID, strings.TrimSpace(note))
	}
	if err := s.deps.Terminal.Write(ctx, sending.Live.TerminalSession, write); err != nil {
		return true, s.deps.Fail(ctx, threadID, sending.ID, s.failure(ctx, err))
	}
	return true, nil
}

func (s *typist) composerReady(
	sending submission.Request[*mapping.AliasDescriptor],
) bool {
	screen, err := s.deps.Screen(sending.Live.TerminalSession)
	return err == nil && screen.BracketedPaste && composer.Empty(sending.Target.Descriptor, screen)
}

func (s *typist) failure(
	ctx context.Context,
	err error,
) error {
	if stopped := s.deps.Parks.Err(ctx, err); errors.Is(stopped, record.ErrStopped) {
		return stopped
	}
	if errors.Is(err, terminal.ErrSessionNotFound) {
		return fmt.Errorf("prompt: send: type: %w", submission.ErrSessionUnavailable)
	}
	return submission.Uncertain(ctx, "type into the composer", err)
}
