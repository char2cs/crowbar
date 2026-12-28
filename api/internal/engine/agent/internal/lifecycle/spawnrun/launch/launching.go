package launch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type launching struct {
	store      ledgerport.Ledger
	plan       step.SelectionPlan
	fork       func(ctx context.Context, req flow.ForkRequest, attachArgv []string) (terminalSessionID string, carried modelselection.Selection, err error)
	record     func(ctx context.Context, runner model.Runner, resumeID string, staged *modelselection.Selection) error
	abandon    func(ctx context.Context, runnerID string, site environment.Paths)
	injections supplier.Injections
}

func NewLaunch(
	store ledgerport.Ledger,
	plan step.SelectionPlan,
	fork func(ctx context.Context, req flow.ForkRequest, attachArgv []string) (terminalSessionID string, carried modelselection.Selection, err error),
	record func(ctx context.Context, runner model.Runner, resumeID string, staged *modelselection.Selection) error,
	abandon func(ctx context.Context, runnerID string, site environment.Paths),
	injections supplier.Injections,
) Launch {
	return &launching{
		store: store, plan: plan, fork: fork, record: record, abandon: abandon, injections: injections,
	}
}

func (l *launching) Run(
	ctx context.Context,
	prepared flow.Prepared,
	assembled flow.Assembled,
) (
	runnerID string,
	err error,
) {
	if err = l.bind(ctx, prepared); err != nil {
		l.abandon(ctx, prepared.RunnerID, prepared.Site)
		return "", failure.BeforeLaunch(err)
	}
	terminalSessionID, carried, err := l.fork(ctx, l.request(prepared, assembled), assembled.AttachArgv)
	if err != nil {
		return "", err
	}
	runner := model.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, TerminalSession: terminalSessionID,
		CurrentChatID: prepared.ThreadID, LaunchModel: carried.Model, LaunchEffort: carried.Effort,
		LaunchPermissionLevel: carried.PermissionLevel,
	}
	if err = l.record(ctx, runner, prepared.Launch.ResumeID, assembled.Staged); err != nil {
		if !errors.Is(err, supplier.ErrProviderExitedDuringStartup) {
			l.injections.Forget(prepared.RunnerID)
		}
		return "", err
	}
	return prepared.RunnerID, nil
}

func (l *launching) request(
	prepared flow.Prepared,
	assembled flow.Assembled,
) flow.ForkRequest {
	d := prepared.Descriptor
	plan := assembled.Plan
	return flow.ForkRequest{
		RunnerID:      prepared.RunnerID,
		ProviderID:    prepared.ProviderID,
		ThreadID:      prepared.ThreadID,
		SpaceID:       prepared.Pre.Record.SpaceID,
		Site:          prepared.Site,
		Argv:          append([]string{plan.Executable}, plan.Argv...),
		Env:           plan.Env,
		PromptMessage: prepared.PromptMessage,
		ArgvSelection: l.Carried(assembled.Selection, d, l.plan.Steps),
		APISelection:  l.Carried(assembled.Selection, d, l.plan.APISteps),
		Resume: runnerexit.ResumeWatch{
			ThreadID: prepared.ThreadID, ProviderID: prepared.ProviderID,
			SessionID: prepared.Launch.ResumeID, Descriptor: d,
		},
	}
}

func (l *launching) Carried(
	selection modelselection.Selection,
	d *spawn.AliasDescriptor,
	steps func(*spawn.AliasDescriptor, modelselection.Selection) []spawn.Step,
) (
	carried modelselection.Selection,
) {
	carried = modelselection.Selection{PermissionLevel: selection.PermissionLevel}
	if selection.Model != "" && len(steps(d, modelselection.Selection{Model: selection.Model})) > 0 {
		carried.Model = selection.Model
	}
	if selection.Effort != "" && len(steps(d, modelselection.Selection{Effort: selection.Effort})) > 0 {
		carried.Effort = selection.Effort
	}
	return carried
}

func (l *launching) bind(
	ctx context.Context,
	prepared flow.Prepared,
) error {
	if prepared.Input.Conversation != "" {
		return bindHandingRecord(ctx, prepared.Launch, l.store, prepared.ThreadID)
	}
	return bindLaunch(ctx, prepared.Launch, l.store, prepared.ThreadID)
}

func bindLaunch(
	ctx context.Context,
	l delivery.SessionLaunch,
	store ledgerport.Ledger,
	threadID string,
) error {
	return appendLaunchRows(ctx, store, threadID, assignedRows(l))
}

func bindHandingRecord(
	ctx context.Context,
	l delivery.SessionLaunch,
	store ledgerport.Ledger,
	threadID string,
) error {
	rows := assignedRows(l)
	if l.AfterLoss {
		marker, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: session.MarkerFromRecord})
		if err != nil {
			return fmt.Errorf("lifecycle: spawn runner: from-record marker: %w", err)
		}
		rows = append(rows, marker)
	}
	return appendLaunchRows(ctx, store, threadID, rows)
}

func assignedRows(
	l delivery.SessionLaunch,
) (
	rows []ledger.Row,
) {
	if l.Assign != nil {
		rows = append(rows, *l.Assign)
	}
	return rows
}

func appendLaunchRows(
	ctx context.Context,
	store ledgerport.Ledger,
	threadID string,
	rows []ledger.Row,
) error {
	if len(rows) == 0 {
		return nil
	}
	if _, _, err := store.Append(ctx, threadID, rows...); err != nil {
		return fmt.Errorf("lifecycle: spawn runner: bind launch: %w", err)
	}
	return nil
}
