package edit

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type writing struct {
	thread interface {
		Create(ctx context.Context, spec creator.Spec) (record.Record, error)
		Start(ctx context.Context, id string) (record.Record, error)
		Fail(ctx context.Context, id, reason string) (record.Record, error)
		Retry(ctx context.Context, id string) (record.Record, error)
		Delete(ctx context.Context, id string) ([]string, error)
		DeleteUnless(ctx context.Context, id string, keep func(context.Context, string) (bool, error)) (bool, error)
		Rename(ctx context.Context, id, title, source string) error
		SetSurface(ctx context.Context, id, surface string) error
		SetPermissionLevel(ctx context.Context, id, level string) error
	}
	stop      halt.Thread
	selection interface {
		SetSelection(ctx context.Context, id, model, effort string) error
	}
	native   native.View
	table    table.Table[runnerexit.Exit]
	attached binding.Attached[*spawn.AliasDescriptor]
}

func (w writing) Create(
	ctx context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	return w.thread.Create(ctx, spec)
}

func (w writing) Start(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return w.thread.Start(ctx, id)
}

func (w writing) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	record.Record,
	error,
) {
	return w.thread.Fail(ctx, id, reason)
}

func (w writing) Retry(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return w.thread.Retry(ctx, id)
}

func (w writing) Stop(
	ctx context.Context,
	id string,
) error {
	return w.stop.Stop(ctx, id)
}

func (w writing) Delete(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	return w.thread.Delete(ctx, id)
}

func (w writing) DeleteUnless(
	ctx context.Context,
	id string,
	keep func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	return w.thread.DeleteUnless(ctx, id, keep)
}

func (w writing) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	return w.thread.Rename(ctx, id, title, source)
}

func (w writing) SetSelection(
	ctx context.Context,
	id string,
	chosen string,
	effort string,
) error {
	return w.selection.SetSelection(ctx, id, chosen, effort)
}

func (w writing) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) (
	terminalSessionID string,
	err error,
) {
	if err = w.thread.SetSurface(ctx, id, surface); err != nil {
		return "", err
	}
	if surface != model.SurfaceTerminal {
		return "", w.native.Hide(ctx, id)
	}
	if err = w.native.Show(ctx, id); err != nil {
		return "", err
	}
	return w.terminalSession(id), nil
}

func (w writing) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	return w.thread.SetPermissionLevel(ctx, id, level)
}

func (w writing) terminalSession(
	id string,
) string {
	runner, ok := w.table.ByThread(id)
	if !ok {
		return ""
	}
	attached, _ := screen.NewTerminalAttached(w.attached).TerminalSession(runner.ID)
	return cmp.Or(attached, runner.TerminalSession)
}
