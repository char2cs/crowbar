package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/preflight"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func (s *Session) preflight(
	ctx context.Context,
	pending []step.Step,
) error {
	if err := ctx.Err(); err != nil {
		return s.interrupt(ctx, err)
	}
	_, due, err := preflight.Pending(ctx, s.env(), pending, s.view(), s.opts)
	var f *halt.Fault
	switch {
	case halt.Interrupted(ctx, err):
		return s.interrupt(ctx, err)
	case errors.As(err, &f):
		return s.failUnstarted(f.Reason, f.Step, f.Cause)
	case err != nil:
		return s.interrupt(ctx, err)
	}
	return s.backUpState(ctx, due)
}

func (s *Session) backUpState(
	ctx context.Context,
	due preflight.Due,
) error {
	if due.Gone != "" {
		s.opts.Log.Warn("migrate: the backup this migration started from is gone; taking a new one", "backup", due.Gone)
	}
	if !due.Copy {
		return nil
	}
	err := s.takeBackup(due.Extra)
	if halt.Interrupted(ctx, err) {
		return s.interrupt(ctx, err)
	}
	if err != nil {
		return s.failUnstarted(halt.Preflight, due.Step, err)
	}
	return nil
}

func (s *Session) takeBackup(
	extra []string,
) error {
	res, err := backup.State(s.home, s.run.id, s.layout, extra, s.opts.FreeBytes)
	if err != nil || res.Path == "" {
		return err
	}
	err = s.led.Append(ledger.Record{Kind: ledger.KindBackup, At: s.now(), Run: s.run.id, Path: res.Path, Bytes: res.Bytes})
	if err != nil {
		return errors.Join(fmt.Errorf("record backup: %w", err), backup.RemoveTree(res.Path))
	}
	s.opts.Log.Info("migrate: backed up the home before migrating it", "backup", res.Path,
		"bytes", res.Bytes, "packed", res.Packed, "restore", backup.RestoreHint(s.home, res.Path))
	return backup.WriteRestoreNote(s.home)
}
