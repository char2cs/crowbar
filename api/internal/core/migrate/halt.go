package migrate

import (
	"errors"
	"fmt"
)

const (
	HaltLayoutNewer      HaltReason = "layout_newer"
	HaltLayoutUnreadable HaltReason = "layout_unreadable"
	HaltLedgerCorrupt    HaltReason = "ledger_corrupt"
	HaltIOFailed         HaltReason = "io_failed"
	HaltPlanFailed       HaltReason = "plan_failed"
	HaltPreflight        HaltReason = "preflight_failed"
	HaltStepFailed       HaltReason = "step_failed"
	HaltVerifyFailed     HaltReason = "verify_failed"
	HaltNoImpl           HaltReason = "no_implementation"
)

type Halt struct {
	Reason  HaltReason `json:"reason"`
	Message string     `json:"message"`
	Step    *ID        `json:"step,omitempty"`
	Phase   string     `json:"phase,omitempty"`
	Layout  int        `json:"layout"`
	Known   int        `json:"known"`
	Run     string     `json:"run,omitempty"`
	Ledger  string     `json:"ledger,omitempty"`
	Backup  string     `json:"backup,omitempty"`
}

func (h *Halt) Error() string {
	return h.Message
}

func (s *Session) refuse(
	reason HaltReason,
	message string,
) {
	s.halt(s.baseHalt(reason, message))
}

func (s *Session) halt(
	h *Halt,
) {
	s.halted.Store(h)
	s.opts.Log.Info("migrate: halted", "reason", string(h.Reason), "message", h.Message)
}

func (s *Session) fail(
	reason HaltReason,
	step Step,
	cause error,
) error {
	h := s.announce(reason, step, cause)
	return haltOrJoin(h, s.recordStepFailure(step, cause, h))
}

func (s *Session) failUnstarted(
	reason HaltReason,
	step Step,
	cause error,
) error {
	h := s.announce(reason, step, cause)
	return haltOrJoin(h, s.recordRunFailure(h))
}

func (s *Session) announce(
	reason HaltReason,
	step Step,
	cause error,
) *Halt {
	h := s.newHalt(reason, step, cause)
	s.halted.Store(h)
	s.opts.Log.Info("migrate: halted", "reason", string(reason), "message", h.Message, "err", cause)
	return h
}

func haltOrJoin(
	h *Halt,
	err error,
) error {
	if err != nil {
		return errors.Join(h, err)
	}
	return h
}

func (s *Session) recordStepFailure(
	step Step,
	cause error,
	h *Halt,
) error {
	if s.run == nil {
		return nil
	}
	failed := s.stepRecord(kindStepFail, step)
	failed.Error = cause.Error()
	if err := s.led.append(failed); err != nil {
		return fmt.Errorf("migrate: record step failure: %w", err)
	}
	return s.endRun(outcomeFailed, h.Message)
}

func (s *Session) recordRunFailure(
	h *Halt,
) error {
	if s.run == nil {
		return nil
	}
	return s.endRun(outcomeFailed, h.Message)
}

func (s *Session) newHalt(
	reason HaltReason,
	step Step,
	cause error,
) *Halt {
	return s.baseHalt(reason, haltMessage(reason, step, s.opts.plain(cause))).at(step)
}

func (s *Session) baseHalt(
	reason HaltReason,
	message string,
) *Halt {
	h := haltAt(s.home, s.cat, s.layout, s.view(), reason, message)
	if s.run != nil {
		h.Run = s.run.id
	}
	return h
}

func haltVerb(
	reason HaltReason,
) string {
	switch reason {
	case HaltPlanFailed:
		return "could not be planned"
	case HaltPreflight, HaltNoImpl:
		return "cannot run"
	case HaltVerifyFailed:
		return "failed verification"
	case HaltLayoutNewer, HaltLayoutUnreadable, HaltLedgerCorrupt, HaltIOFailed, HaltStepFailed:
		return "failed"
	}
	return "failed"
}

func haltMessage(
	reason HaltReason,
	step Step,
	cause error,
) string {
	return fmt.Sprintf("migration step %d %q %s: %v", step.Number, step.Name, haltVerb(reason), cause)
}
