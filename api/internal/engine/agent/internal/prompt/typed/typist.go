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
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/inputline"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/sigil"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type typist struct {
	deps Deps
	line inputline.Line
}

func NewSender(
	deps Deps,
) Sender {
	return &typist{deps: deps, line: inputline.New(inputline.Deps{
		Await:    deps.Await,
		Terminal: deps.Terminal,
		Free:     composer.Free,
		Drafted:  composer.Drafted,
		Covered: func(
			d *mapping.AliasDescriptor,
			screen modelterminal.ScreenState,
		) bool {
			return !composer.Shown(d, screen) && deps.Dialog(d, screen.Text)
		},
		Submit: composer.Submit,
		Limit:  inputline.Patience,
	})}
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
	written, err := s.write(ctx, sending)
	if err != nil {
		return submission.Submission{}, true, err
	}
	err = s.paste(ctx, sending, written)
	if errors.Is(err, submission.ErrNotTypeable) {
		return submission.Submission{}, false, nil
	}
	if err != nil {
		return submission.Submission{}, true, err
	}
	if err := s.line.Submit(ctx, sending.Live.TerminalSession, sending.Target.Descriptor); err != nil {
		return submission.Submission{}, true, s.deps.Fail(ctx, sending.Record.ID, sending.ID, s.failure(ctx, err))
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

func (s *typist) write(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	written message,
	err error,
) {
	written.descriptor = sending.Target.Descriptor
	written.needsRestart, err = s.deps.Selection(ctx, sending.Record.ID, sending.Live, sending.Target.Descriptor)
	if err != nil {
		return message{}, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	chars, escape := sigil.Leading(sending.Target.Descriptor)
	guarded := s.deps.GuardSigils(chars, escape, sending.Record.ID, sending.Text)
	written.dispatch, err = s.deps.Dispatch(sending.Record.ID, guarded)
	if err != nil {
		return message{}, fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	return written, nil
}

func (s *typist) paste(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
	written message,
) (
	err error,
) {
	st, err := s.deps.Ledger.State(ctx, sending.Record.ID)
	if err != nil {
		return fmt.Errorf("prompt: send: thread work: %w", err)
	}
	words, err := s.wording(st, sending, written)
	if err != nil {
		return err
	}
	if err := s.awaitLine(ctx, st, sending); err != nil {
		return err
	}
	s.deps.InTurnOrder(sending.Record.ID, func() {
		err = s.pasteLocked(ctx, sending, written, words)
	})
	return err
}

func (s *typist) wording(
	st ledger.State,
	sending submission.Request[*mapping.AliasDescriptor],
	written message,
) (
	string,
	error,
) {
	if err := requireTypeable(st, sending); err != nil {
		return "", err
	}
	if s.deps.TakesWhileWorking(st, sending.Live, sending.Target.Descriptor) {
		return written.whileWorking(st)
	}
	return written.whileIdle(st)
}

func (s *typist) awaitLine(
	ctx context.Context,
	st ledger.State,
	sending submission.Request[*mapping.AliasDescriptor],
) error {
	d := sending.Target.Descriptor
	if s.deps.TakesWhileWorking(st, sending.Live, d) {
		return s.deps.Parks.Err(ctx, s.line.Free(ctx, sending.Live.TerminalSession, d))
	}
	screen, err := s.deps.Screen(sending.Live.TerminalSession)
	if err != nil || !composer.Free(d, screen) {
		return submission.ErrNotTypeable
	}
	return nil
}

func (s *typist) pasteLocked(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
	written message,
	words string,
) error {
	threadID := sending.Record.ID
	current, ok := s.deps.Unending(sending.Live.ID)
	if !ok || current.CurrentChatID != threadID {
		return submission.ErrNotTypeable
	}
	entry := ledger.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text, Dispatch: words,
		Delivery: prompt.DeliveryType, Carrier: sending.Live.ID,
	}
	entry.Admit = func(st ledger.State) (err error) {
		words, err = s.wording(st, sending, written)
		return err
	}
	note, err := s.deps.Record(ctx, entry)
	if err != nil {
		return err
	}
	if note != "" {
		s.deps.RecordInjection(sending.Live.ID, strings.TrimSpace(note))
	}
	if err := s.deps.Terminal.Write(ctx, sending.Live.TerminalSession, composer.Paste(note+words)); err != nil {
		return s.deps.Fail(ctx, threadID, sending.ID, s.failure(ctx, err))
	}
	return nil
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
