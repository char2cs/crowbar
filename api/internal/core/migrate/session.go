package migrate

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

var _ PostOpenRunner = (*Session)(nil)

type Session struct {
	home     home.Home
	cat      *Catalog
	opts     Options
	lock     *homeLock
	layout   int
	begun    ledgerView
	led      *ledger
	run      *runState
	again    rerun
	halted   atomic.Pointer[Halt]
	progress atomic.Pointer[Progress]
}

func Begin(
	ctx context.Context,
	h home.Home,
	cat *Catalog,
	opts Options,
) (
	session *Session,
	err error,
) {
	if err = createHome(h); err != nil {
		return nil, err
	}
	session = &Session{home: h, cat: cat, opts: opts.withDefaults()}
	lock, err := lockHome(h)
	switch {
	case errors.Is(err, ErrHomeLocked):
		return nil, err
	case err != nil:
		session.refuse(HaltIOFailed, session.opts.plain(err).Error())
	default:
		session.lock = lock
		session.load(ctx)
	}
	return session, nil
}

func (s *Session) load(
	ctx context.Context,
) {
	read := readHome(s.home, s.cat)
	s.layout = read.layout
	if read.refusal != nil {
		s.refuse(read.refusal.reason, read.refusal.message)
		return
	}
	s.begun = read.view
	if err := s.tidy(); err != nil {
		s.refuse(HaltIOFailed, s.opts.plain(err).Error())
		return
	}
	s.again = s.cat.recurring(ctx, s.env(), s.layout, s.begun)
}

func (s *Session) tidy() error {
	if err := cleanPartialBackups(s.home); err != nil {
		return err
	}
	if err := s.closeDanglingRun(); err != nil {
		return err
	}
	return pruneBackups(s.home, s.view(), s.opts.Log)
}

func (s *Session) env() Env {
	return Env{Home: s.home, Log: s.opts.Log, History: History{home: s.home, view: s.view()}}
}

func (s *Session) closeDanglingRun() error {
	end, ok := s.cat.endOfDangling(s.layout, s.begun)
	if !ok {
		return nil
	}
	if _, err := s.openForAppend(); err != nil {
		return fmt.Errorf("close unfinished run %s: open ledger: %w", end.run, err)
	}
	if err := s.writeRunEnd(end.run, nil, end.outcome, end.detail); err != nil {
		return fmt.Errorf("close unfinished run %s: %w", end.run, err)
	}
	s.opts.Log.Info("migrate: closed a run that never ended", "run", end.run, "outcome", end.outcome)
	return nil
}

func (c *Catalog) endOfDangling(
	layout int,
	v ledgerView,
) (
	runEnd,
	bool,
) {
	start, ok := v.danglingRun()
	if !ok {
		return runEnd{}, false
	}
	left := stepNumbers(c.pending(layout, v, nil))
	undone := slices.ContainsFunc(start.Pending, func(n int) bool {
		s, known := c.step(n)
		return !known || slices.Contains(left, n) || s.Recurs && !v.doneIn(start.Run, n)
	})
	if undone {
		return runEnd{start.Run, outcomeInterrupted, "the process stopped before the run ended"}, true
	}
	return runEnd{start.Run, outcomeCompleted, ""}, true
}

func (c *Catalog) settled(
	layout int,
	v ledgerView,
) ledgerView {
	if end, ok := c.endOfDangling(layout, v); ok {
		return v.ended(end.record(time.Time{}, layout, nil))
	}
	return v
}

func (s *Session) Halt() *Halt {
	return s.halted.Load()
}

func (s *Session) Progress() Progress {
	if p := s.progress.Load(); p != nil {
		return *p
	}
	return Progress{}
}

func (s *Session) Close() error {
	var ledgerErr, lockErr error
	if s.led != nil {
		ledgerErr = s.led.Close()
	}
	if s.lock != nil {
		lockErr = s.lock.Close()
	}
	return errors.Join(ledgerErr, lockErr)
}

func (s *Session) view() ledgerView {
	if s.led != nil {
		return s.led.view
	}
	return s.begun
}

func (s *Session) openForAppend() (
	*ledger,
	error,
) {
	if s.led != nil {
		return s.led, nil
	}
	l, err := openLedger(ledgerPath(s.home))
	if err != nil {
		return nil, err
	}
	s.led = l
	return l, nil
}

func (s *Session) now() time.Time {
	return s.opts.Clock().UTC()
}

func (s *Session) pending() []Step {
	return s.cat.pending(s.layout, s.view(), s.again)
}

func (c *Catalog) pending(
	layout int,
	v ledgerView,
	again rerun,
) []Step {
	return c.order(layout, func(s Step) bool {
		return !s.bumps() && v.applied(s.Number, s.Name) && !again[s.Number]
	})
}

func (c *Catalog) recurring(
	ctx context.Context,
	env Env,
	layout int,
	v ledgerView,
) (
	again rerun,
) {
	again = rerun{}
	for _, s := range c.steps {
		skipped := !s.Recurs || s.From < layout
		if skipped || !v.applied(s.Number, s.Name) {
			continue
		}
		env.Earlier, env.Notes = v.checkpoints(s.Number, s.Name), v.notes(s.Number, s.Name)
		plan, err := s.Plan(ctx, env)
		if err != nil {
			env.Log.WarnContext(ctx, "migrate: a step that runs again could not be planned; it is skipped this boot",
				"step", s.Number, "name", s.Name, "err", err)
			continue
		}
		if !plan.Empty() {
			again[s.Number] = true
		}
	}
	return again
}
