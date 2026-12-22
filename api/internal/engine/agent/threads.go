package agent

import (
	"cmp"
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type Threads struct {
	thread   *thread.Thread
	prompt   *prompt.Prompt
	records  *store.Store
	request  command.Request
	cancel   command.Cancel
	stop     halt.Thread
	native   native.View
	table    table.Table[runnerexit.Exit]
	attached binding.Attached[*spawn.AliasDescriptor]
	running  presence.Running
	offset   threadport.Offset
}

func newThreads(
	ports Ports,
	stage *graph.Built,
) *Threads {
	return &Threads{
		thread:   stage.Thread,
		prompt:   stage.Prompt.Prompt,
		records:  stage.Records,
		request:  stage.Moves.Request,
		cancel:   stage.Stop.Moves,
		stop:     stage.Stop.Thread,
		native:   stage.Native,
		table:    stage.Live.Table,
		attached: stage.Live.Attached,
		running:  stage.Live.Running,
		offset:   ports.ThreadOffset,
	}
}

func (t *Threads) Move(
	ctx context.Context,
	id string,
	move modelrunner.Move,
) (
	bool,
	error,
) {
	return t.request.Request(ctx, id, move)
}

func (t *Threads) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	return t.cancel.Cancel(ctx, id, reason)
}

func (t *Threads) Start(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Start(ctx, id)
}

func (t *Threads) Create(
	ctx context.Context,
	spec ThreadSpec,
) (
	Thread,
	error,
) {
	return t.thread.Create(ctx, spec)
}

func (t *Threads) Get(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Get(ctx, id)
}

func (t *Threads) List(
	ctx context.Context,
	spaceID string,
) (
	[]Thread,
	error,
) {
	return t.records.ListBySpace(ctx, spaceID)
}

func (t *Threads) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	return t.thread.Rename(ctx, id, title, source)
}

func (t *Threads) Delete(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	return t.thread.Delete(ctx, id)
}

func (t *Threads) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	return t.thread.State(ctx, id)
}

func (t *Threads) Stop(
	ctx context.Context,
	id string,
) error {
	return t.stop.Stop(ctx, id)
}

func (t *Threads) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return t.records.Deleted(ctx, id)
}

func (t *Threads) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	return t.thread.ApplyMove(ctx, id, requestID, note)
}

func (t *Threads) FailMove(
	ctx context.Context,
	id string,
	requestID string,
	reason string,
) error {
	return t.thread.FailMove(ctx, id, requestID, reason)
}

func (t *Threads) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	Thread,
	error,
) {
	return t.thread.Fail(ctx, id, reason)
}

func (t *Threads) Retry(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Retry(ctx, id)
}

func (t *Threads) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	return t.thread.SetPermissionLevel(ctx, id, level)
}

func (t *Threads) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) (
	terminalSessionID string,
	err error,
) {
	if err = t.thread.SetSurface(ctx, id, surface); err != nil {
		return "", err
	}
	if surface != SurfaceTerminal {
		return "", t.native.Hide(ctx, id)
	}
	if err = t.native.Show(ctx, id); err != nil {
		return "", err
	}
	return t.terminalSession(id), nil
}

func (t *Threads) terminalSession(
	id string,
) string {
	runner, ok := t.table.ByThread(id)
	if !ok {
		return ""
	}
	attached, _ := screen.NewTerminalAttached(t.attached).TerminalSession(runner.ID)
	return cmp.Or(attached, runner.TerminalSession)
}

func (t *Threads) SetSelection(
	ctx context.Context,
	id string,
	model string,
	effort string,
) error {
	return t.prompt.SetSelection(ctx, id, model, effort)
}

func (t *Threads) IsWorking(
	id domainthread.ID,
) bool {
	return t.running.Is(id.String())
}

func (t *Threads) Cwd(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	return lookup.NewDirs(t.records.Get).Cwd(ctx, id)
}

func (t *Threads) Snapshot(
	ctx context.Context,
	space string,
) (
	threads []Thread,
	offset int64,
	err error,
) {
	offset, err = t.offset.Offset(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("agent: snapshot of %s: offset: %w", space, err)
	}
	threads, err = t.records.ListBySpace(ctx, space)
	if err != nil {
		return nil, 0, fmt.Errorf("agent: snapshot of %s: %w", space, err)
	}
	return threads, offset, nil
}
