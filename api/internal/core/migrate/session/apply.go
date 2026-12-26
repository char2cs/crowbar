package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	skippedNote = "skipped"
	openingName = "opening your data"
)

var errNoImpl = errors.New("no implementation in this build")

func (s *Session) RunPreOpen(
	ctx context.Context,
	impls apply.Routines,
) error {
	return s.runPhase(ctx, step.PreOpen, impls)
}

func (s *Session) RunPostOpen(
	ctx context.Context,
	impls apply.Routines,
) error {
	return s.runPhase(ctx, step.PostOpen, impls)
}

func (s *Session) runPhase(
	ctx context.Context,
	phase step.Phase,
	impls apply.Routines,
) error {
	if h := s.halted.Load(); h != nil {
		return h
	}
	if err := s.admit(phase, impls); err != nil {
		return err
	}
	if err := s.ensureRun(ctx, phase); err != nil {
		return err
	}
	for {
		next := s.pending()
		if len(next) == 0 || next[0].Phase != phase {
			return s.finish()
		}
		if err := ctx.Err(); err != nil {
			return s.interrupt(ctx, err)
		}
		if err := s.runStep(ctx, next[0], impls[next[0].Number]); err != nil {
			return err
		}
	}
}

func (s *Session) ensureRun(
	ctx context.Context,
	phase step.Phase,
) error {
	pending := s.pending()
	if len(pending) == 0 || s.run != nil {
		return nil
	}
	if phase == step.PostOpen {
		return errors.New("migrate: post-open steps are pending but RunPreOpen has not started a run")
	}
	if err := s.beginRun(pending); err != nil {
		return err
	}
	return s.preflight(ctx, pending)
}

func (s *Session) admit(
	phase step.Phase,
	impls apply.Routines,
) error {
	if err := s.checkKnown(impls); err != nil {
		return err
	}
	pending := s.pending()
	blockedByPreOpen := phase == step.PostOpen && len(pending) > 0 && pending[0].Phase == step.PreOpen
	if blockedByPreOpen {
		return fmt.Errorf("migrate: post-open steps cannot run while pre-open step %d %q is pending",
			pending[0].Number, pending[0].Name)
	}
	if missing, ok := unimplemented(leading(pending, phase), impls.Has); ok {
		return s.failUnstarted(halt.NoImpl, missing, errNoImpl)
	}
	return nil
}

func unimplemented(
	steps []step.Step,
	implemented func(number int) bool,
) (
	step.Step,
	bool,
) {
	i := slices.IndexFunc(steps, func(s step.Step) bool { return !implemented(s.Number) })
	if i < 0 {
		return step.Step{}, false
	}
	return steps[i], true
}

func (s *Session) checkKnown(
	impls apply.Routines,
) error {
	for _, n := range slices.Sorted(maps.Keys(impls)) {
		if !s.cat.Has(n) {
			return fmt.Errorf("migrate: unknown implementation for step %d: the catalog has no such step", n)
		}
	}
	return nil
}

func leading(
	pending []step.Step,
	phase step.Phase,
) []step.Step {
	n := 0
	for n < len(pending) && pending[n].Phase == phase {
		n++
	}
	return pending[:n]
}

func (s *Session) runStep(
	ctx context.Context,
	current step.Step,
	implementation apply.Routine,
) error {
	progress := step.Progress{Phase: current.Phase, Step: current.ID(), Index: s.run.done + 1, Total: s.run.total}
	s.progress.Store(&progress)
	if err := s.led.Append(s.stepRecord(ledger.KindStepStart, current)); err != nil {
		return s.stepError(ctx, halt.StepFailed, current, fmt.Errorf("record start: %w", err))
	}
	s.opts.Log.InfoContext(ctx, "migrate: step started", "step", current.Number, "name", current.Name, "phase", current.Phase.String())
	env := s.env()
	env.Told = s.teller(progress)
	cp := savepoint.New(s.led, s.run.id, current.ID(), s.now)
	counts, err := implementation.Apply(ctx, env, cp)
	if err != nil {
		return s.attemptFailed(ctx, halt.StepFailed, current, cp, err)
	}
	if implementation.Verify == nil {
		return s.complete(ctx, current, cp, counts)
	}
	if err := implementation.Verify(ctx, env); err != nil {
		return s.attemptFailed(ctx, halt.VerifyFailed, current, cp, err)
	}
	return s.complete(ctx, current, cp, counts)
}

func (s *Session) attemptFailed(
	ctx context.Context,
	reason halt.Reason,
	current step.Step,
	cp *savepoint.Checkpoints,
	err error,
) error {
	if s.again[current.Number] && !halt.Interrupted(ctx, err) {
		return s.skipAgain(ctx, current, cp, err)
	}
	return s.stepError(ctx, reason, current, err)
}

func (s *Session) stepError(
	ctx context.Context,
	reason halt.Reason,
	current step.Step,
	err error,
) error {
	if halt.Interrupted(ctx, err) {
		return s.interrupt(ctx, err)
	}
	return s.fail(reason, current, err)
}

func (s *Session) complete(
	ctx context.Context,
	current step.Step,
	cp *savepoint.Checkpoints,
	counts tally.Counts,
) error {
	s.teller(*s.progress.Load())("saving to disk")
	if err := s.opts.Flush(s.home.Root()); err != nil {
		return s.stepError(ctx, halt.StepFailed, current, fmt.Errorf("make the step durable: %w", err))
	}
	if current.Bumps() {
		if err := durable.WriteLayout(s.home, current.To); err != nil {
			return s.stepError(ctx, halt.StepFailed, current, err)
		}
		s.layout = current.To
	}
	total := cp.Total()
	total.Add(counts)
	done := s.stepRecord(ledger.KindStepDone, current)
	done.Counts, done.Outcome = total, ledger.OutcomeApplied
	if err := s.led.Append(done); err != nil {
		return s.stepError(ctx, halt.StepFailed, current, fmt.Errorf("record step.done: %w", err))
	}
	delete(s.again, current.Number)
	s.run.done++
	s.run.counts.Add(total)
	s.opts.Log.InfoContext(ctx, "migrate: step done", "step", current.Number, "name", current.Name, "counts", total)
	return nil
}

func (s *Session) skipAgain(
	ctx context.Context,
	current step.Step,
	cp *savepoint.Checkpoints,
	cause error,
) error {
	s.opts.Log.WarnContext(ctx, "migrate: a step that runs again failed; it is skipped this boot",
		"step", current.Number, "name", current.Name, "err", cause)
	failed := s.stepRecord(ledger.KindStepFail, current)
	failed.Error = cause.Error()
	if err := errors.Join(s.led.Append(failed), cp.Note(skippedNote, tally.Note{Detail: cause.Error()})); err != nil {
		return s.stepError(ctx, halt.StepFailed, current, fmt.Errorf("record the skip: %w", err))
	}
	delete(s.again, current.Number)
	s.run.done++
	return nil
}

func (s *Session) beginRun(
	pending []step.Step,
) error {
	l, err := s.openForAppend()
	if err != nil {
		return s.fail(halt.StepFailed, pending[0], fmt.Errorf("open ledger: %w", err))
	}
	at := s.now()
	started := &runState{id: at.Format(outcome.IDLayout), total: len(pending), counts: tally.Counts{}}
	layoutFrom := s.layout
	err = l.Append(ledger.Record{
		Kind:    ledger.KindRunStart,
		At:      at,
		Run:     started.id,
		Version: s.opts.Version,
		From:    &layoutFrom,
		Pending: catalog.Numbers(pending),
	})
	if err != nil {
		return s.fail(halt.StepFailed, pending[0], fmt.Errorf("start run %s: %w", started.id, err))
	}
	s.run = started
	return nil
}

func (s *Session) teller(
	progress step.Progress,
) func(detail string) {
	return func(detail string) {
		told := progress
		told.Step.Name, _, _ = strings.Cut(progress.Step.Name, ": ")
		told.Step.Name += ": " + detail
		s.progress.Store(&told)
	}
}

func (s *Session) finish() error {
	if s.run == nil || len(s.pending()) > 0 {
		return nil
	}
	s.opening()
	if err := s.endRun(ledger.OutcomeCompleted, ""); err != nil {
		s.opts.Log.Warn("migrate: every step is done but the run could not be closed", "run", s.run.id, "err", err)
		s.run = nil
	}
	return nil
}

func (s *Session) opening() {
	last := s.progress.Load()
	if last == nil {
		return
	}
	opening := *last
	opening.Step.Name = openingName
	s.progress.Store(&opening)
}

func (s *Session) interrupt(
	ctx context.Context,
	cause error,
) error {
	if !errors.Is(cause, ctx.Err()) {
		cause = errors.Join(ctx.Err(), cause)
	}
	s.opts.Log.Info("migrate: run interrupted", "run", s.run.id, "cause", cause)
	if err := s.endRun(ledger.OutcomeInterrupted, cause.Error()); err != nil {
		return errors.Join(cause, err)
	}
	return cause
}

func (s *Session) endRun(
	result string,
	detail string,
) error {
	if err := s.writeRunEnd(s.run.id, s.run.counts, result, detail); err != nil {
		return err
	}
	s.run = nil
	return nil
}

func (s *Session) writeRunEnd(
	id string,
	counts tally.Counts,
	result string,
	detail string,
) error {
	end := outcome.End{Run: id, Outcome: result, Detail: detail}
	if err := s.led.Append(end.Record(s.now(), s.layout, counts)); err != nil {
		return fmt.Errorf("migrate: end run %s: %w", id, err)
	}
	return nil
}

func (s *Session) stepRecord(
	kind string,
	current step.Step,
) ledger.Record {
	return ledger.Record{
		Kind:  kind,
		At:    s.now(),
		Run:   s.run.id,
		Step:  current.Number,
		Name:  current.Name,
		Phase: current.Phase.String(),
	}
}
