package session

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/check"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/history"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/lock"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/option"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/tree"
)

func Inspect(
	ctx context.Context,
	h home.Home,
	cat *catalog.Catalog,
	implemented func(number int) bool,
	opts option.Options,
) (
	out report.Report,
	err error,
) {
	opts = opts.WithDefaults()
	read := check.Home(h, cat)
	if read.Refusal != nil {
		return report.Report{}, halt.Locate(h, cat.Known(), read.Layout, read.View, read.Refusal.Reason, read.Refusal.Message)
	}
	settled := cat.Settled(read.Layout, read.View)
	haltOf := func(f *halt.Fault) *halt.Halt {
		message := halt.Message(f.Reason, f.Step, opts.Plain(f.Cause))
		return halt.Locate(h, cat.Known(), read.Layout, settled, f.Reason, message).At(f.Step)
	}
	env := step.Env{Home: h, Log: opts.Log, History: history.New(h, settled)}
	pending := cat.Pending(read.Layout, settled, cat.Recurring(ctx, env, read.Layout, settled))
	if missing, ok := unimplemented(leading(pending, step.PreOpen), implemented); ok {
		return report.Report{}, haltOf(&halt.Fault{Reason: halt.NoImpl, Step: missing, Cause: errNoImpl})
	}
	plans, due, err := check.Pending(ctx, env, pending, settled, opts)
	var f *halt.Fault
	if errors.As(err, &f) {
		return report.Report{}, haltOf(f)
	}
	if err != nil {
		return report.Report{}, err
	}
	if missing, ok := unimplemented(pending, implemented); ok {
		return report.Report{}, haltOf(&halt.Fault{Reason: halt.NoImpl, Step: missing, Cause: errNoImpl})
	}
	return describe(h, cat, read, pending, plans, due)
}

func describe(
	h home.Home,
	cat *catalog.Catalog,
	read check.Read,
	pending []step.Step,
	plans []change.Plan,
	due check.Due,
) (
	out report.Report,
	err error,
) {
	steps := make([]report.StepPlan, 0, len(pending))
	for i, pendingStep := range pending {
		steps = append(steps, report.StepPlan{Step: pendingStep, Plan: plans[i]})
	}
	out = report.Report{
		Home: h.Root(), Layout: read.Layout, Known: cat.Known(),
		LockHeld: lock.Probe(h), Steps: steps,
		Backup: report.BackupPlan{Required: due.Copy, Bytes: due.Bytes, FreeBytes: due.Free, Kept: due.Kept},
	}
	if last, ok := read.View.LastRun(); ok {
		out.Last = &last
	}
	backups, err := backup.List(h)
	if err != nil {
		return report.Report{}, err
	}
	for _, path := range backups {
		out.Backups = append(out.Backups, report.BackupFile{Path: path, Bytes: tree.Size(path)})
	}
	out.RestoreNote = backup.NotePath(h)
	return out, nil
}
