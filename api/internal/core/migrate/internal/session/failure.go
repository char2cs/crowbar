package session

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func (s *Session) refuse(
	reason halt.Reason,
	message string,
) {
	s.setHalt(s.baseHalt(reason, message))
}

func (s *Session) setHalt(
	h *halt.Halt,
) {
	s.halted.Store(h)
	s.opts.Log.Info("migrate: halted", "reason", string(h.Reason), "message", h.Message)
}

func (s *Session) fail(
	reason halt.Reason,
	current step.Step,
	cause error,
) error {
	h := s.announce(reason, current, cause)
	return haltOrJoin(h, s.recordStepFailure(current, cause, h))
}

func (s *Session) failUnstarted(
	reason halt.Reason,
	current step.Step,
	cause error,
) error {
	h := s.announce(reason, current, cause)
	return haltOrJoin(h, s.recordRunFailure(h))
}

func (s *Session) announce(
	reason halt.Reason,
	current step.Step,
	cause error,
) *halt.Halt {
	h := s.newHalt(reason, current, cause)
	s.halted.Store(h)
	s.opts.Log.Info("migrate: halted", "reason", string(reason), "message", h.Message, "err", cause)
	return h
}

func haltOrJoin(
	h *halt.Halt,
	err error,
) error {
	if err != nil {
		return errors.Join(h, err)
	}
	return h
}

func (s *Session) recordStepFailure(
	current step.Step,
	cause error,
	h *halt.Halt,
) error {
	if s.run == nil {
		return nil
	}
	failed := s.stepRecord(ledger.KindStepFail, current)
	failed.Error = cause.Error()
	if err := s.led.Append(failed); err != nil {
		return fmt.Errorf("migrate: record step failure: %w", err)
	}
	return s.endRun(ledger.OutcomeFailed, h.Message)
}

func (s *Session) recordRunFailure(
	h *halt.Halt,
) error {
	if s.run == nil {
		return nil
	}
	return s.endRun(ledger.OutcomeFailed, h.Message)
}

func (s *Session) newHalt(
	reason halt.Reason,
	current step.Step,
	cause error,
) *halt.Halt {
	return s.baseHalt(reason, halt.Message(reason, current, s.opts.Plain(cause))).At(current)
}

func (s *Session) baseHalt(
	reason halt.Reason,
	message string,
) *halt.Halt {
	h := halt.Locate(s.home, s.cat.Known(), s.layout, s.view(), reason, message)
	if s.run != nil {
		h.Run = s.run.id
	}
	return h
}
