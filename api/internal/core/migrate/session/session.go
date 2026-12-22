package session

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/lock"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/preflight"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type Session struct {
	home     home.Home
	cat      *catalog.Catalog
	opts     apply.Options
	lock     *lock.Held
	layout   int
	begun    outcome.View
	led      *ledger.Ledger
	run      *runState
	again    catalog.Rerun
	halted   atomic.Pointer[halt.Halt]
	progress atomic.Pointer[step.Progress]
}

func Begin(
	ctx context.Context,
	h home.Home,
	cat *catalog.Catalog,
	opts apply.Options,
) (
	session *Session,
	err error,
) {
	if err = createHome(h); err != nil {
		return nil, err
	}
	session = &Session{home: h, cat: cat, opts: opts.WithDefaults()}
	prepare := session.load
	if preflight.Unused(h) {
		prepare = session.adopt
	}
	held, err := lock.Lock(h)
	switch {
	case errors.Is(err, lock.ErrHomeLocked):
		return nil, err
	case err != nil:
		session.refuse(halt.IOFailed, session.opts.Plain(err).Error())
	default:
		session.lock = held
		prepare(ctx)
	}
	return session, nil
}

func createHome(
	h home.Home,
) error {
	if err := os.MkdirAll(h.Root(), durable.PrivateDirMode); err != nil {
		return fmt.Errorf("migrate: create home: %w", err)
	}
	return nil
}

func (s *Session) Halt() *halt.Halt {
	return s.halted.Load()
}

func (s *Session) Progress() step.Progress {
	if p := s.progress.Load(); p != nil {
		return *p
	}
	return step.Progress{}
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

func (s *Session) view() outcome.View {
	if s.led != nil {
		return outcome.Of(s.led.Records())
	}
	return s.begun
}

func (s *Session) env() step.Env {
	return step.Env{Home: s.home, Log: s.opts.Log, History: step.NewHistory(s.home, s.view())}
}

func (s *Session) openForAppend() (
	*ledger.Ledger,
	error,
) {
	if s.led != nil {
		return s.led, nil
	}
	l, err := ledger.Open(ledger.Path(s.home))
	if err != nil {
		return nil, err
	}
	s.led = l
	return l, nil
}

func (s *Session) now() time.Time {
	return s.opts.Clock().UTC()
}

func (s *Session) pending() []step.Step {
	return s.cat.Pending(s.layout, s.view(), s.again)
}

func (s *Session) adopt(
	ctx context.Context,
) {
	if err := durable.WriteLayout(s.home, s.cat.Known()); err != nil {
		s.refuse(halt.IOFailed, s.opts.Plain(err).Error())
		return
	}
	s.load(ctx)
}

func (s *Session) load(
	ctx context.Context,
) {
	read := preflight.Home(s.home, s.cat)
	s.layout = read.Layout
	if read.Refusal != nil {
		s.refuse(read.Refusal.Reason, read.Refusal.Message)
		return
	}
	s.begun = read.View
	if err := s.tidy(); err != nil {
		s.refuse(halt.IOFailed, s.opts.Plain(err).Error())
		return
	}
	s.again = s.cat.Recurring(ctx, s.env(), s.layout, s.begun)
}

func (s *Session) tidy() error {
	if err := backup.CleanPartial(s.home); err != nil {
		return err
	}
	if err := s.closeDanglingRun(); err != nil {
		return err
	}
	return s.pruneBackups()
}

func (s *Session) pruneBackups() error {
	last, ok := s.view().LastRun()
	if !ok || last.Outcome != ledger.OutcomeCompleted {
		return nil
	}
	return backup.Prune(s.home, s.opts.Log)
}

func (s *Session) closeDanglingRun() error {
	end, ok := s.cat.EndOfDangling(s.layout, s.begun)
	if !ok {
		return nil
	}
	if _, err := s.openForAppend(); err != nil {
		return fmt.Errorf("close unfinished run %s: open ledger: %w", end.Run, err)
	}
	if err := s.writeRunEnd(end.Run, nil, end.Outcome, end.Detail); err != nil {
		return fmt.Errorf("close unfinished run %s: %w", end.Run, err)
	}
	s.opts.Log.Info("migrate: closed a run that never ended", "run", end.Run, "outcome", end.Outcome)
	return nil
}
