package exporter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var errLapseStore = errors.New("lapse store down")

type recordingLease struct {
	idleLease
	lapsed map[string]problem.Problem
	dead   []error
	err    error
}

func (r *recordingLease) Lapse(
	ctx context.Context,
	id string,
	failure problem.Problem,
) error {
	r.lapsed[id] = failure
	r.dead = append(r.dead, ctx.Err())
	return r.err
}

type lapseCase struct {
	name     string
	entry    string
	starts   []string
	failure  error
	results  []any
	leaseErr error
	want     map[string]problem.Problem
	joined   bool
}

func (c lapseCase) check(
	t *testing.T,
) {
	lease := &recordingLease{lapsed: map[string]problem.Problem{}, err: c.leaseErr}
	instance := &fakeInstance{err: c.failure, results: c.results}
	instance.inspect = func(ctx context.Context) {
		for _, id := range c.starts {
			callstate.NewCallStates().RecordOperation(ctx, id)
		}
	}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, lease, "git", "Demo")
	built := userContext(t)
	built.Operation = c.entry
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := exports.Action(ctx, "a", built, "{}")

	require.Equal(t, c.want, lease.lapsed)
	for _, dead := range lease.dead {
		require.NoError(t, dead)
	}
	require.Equal(t, c.joined, errors.Is(err, c.leaseErr) && c.leaseErr != nil)
	if c.failure != nil {
		require.ErrorIs(t, err, c.failure)
	}
}

func TestADeadCallLapsesItsOperation(t *testing.T) {
	trapped := errors.New("call action crashed: unreachable")
	crashed := problem.Problem{Code: problem.Internal, Message: trapped.Error()}
	timedOut := problem.Problem{Code: problem.Timeout, Message: "timed out"}
	approval := problem.Problem{Code: problem.NeedsApproval, Message: "Demo needs approval in Settings › Extensions", Extension: "git"}
	unapproved := []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{Failed: true, Err: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}}}}
	refused := []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{Failed: true, Err: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}}}}
	away := problem.New(problem.Unavailable, "git is restarting")
	ok := []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{}}
	failed := []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{Failed: true, Err: wittypes.ErrorFailed{Value: "no"}}}
	tests := []lapseCase{
		{name: "a trap carries its text", entry: "op-1", failure: trapped, want: map[string]problem.Problem{"op-1": crashed}},
		{name: "a cause keeps its own code", entry: "op-1", failure: away, want: map[string]problem.Problem{"op-1": {Code: problem.Unavailable, Message: away.Error()}}},
		{name: "a wall clock stop timed out", entry: "op-1", failure: budget.ErrWallClock, want: map[string]problem.Problem{"op-1": timedOut}},
		{name: "a passed deadline timed out", entry: "op-1", failure: context.DeadlineExceeded, want: map[string]problem.Problem{"op-1": timedOut}},
		{name: "a missing grant asks for approval", entry: "op-1", failure: verdict.Unapproved{Reason: "needs approval: x"}, want: map[string]problem.Problem{"op-1": approval}},
		{name: "an operation started by the call", starts: []string{"op-2"}, failure: trapped, want: map[string]problem.Problem{"op-2": crashed}},
		{name: "every operation the call was given or started", entry: "op-1", starts: []string{"op-2", "op-3"}, failure: trapped, want: map[string]problem.Problem{"op-1": crashed, "op-2": crashed, "op-3": crashed}},
		{name: "a closed operation does not stop the others", starts: []string{"op-2", "op-3"}, failure: trapped, leaseErr: problem.New(problem.Conflict, "closed"), want: map[string]problem.Problem{"op-2": crashed, "op-3": crashed}},
		{name: "a call without an operation", failure: trapped, want: map[string]problem.Problem{}},
		{name: "an error the guest returns", entry: "op-1", results: failed, want: map[string]problem.Problem{}},
		{name: "a refused approval the guest returns", entry: "op-1", starts: []string{"op-2"}, results: unapproved, want: map[string]problem.Problem{"op-1": approval, "op-2": approval}},
		{name: "a refused approval without an operation", results: unapproved, want: map[string]problem.Problem{}},
		{name: "a refused approval keeps a lapse failure", entry: "op-1", results: unapproved, leaseErr: errLapseStore, want: map[string]problem.Problem{"op-1": approval}, joined: true},
		{name: "a refusal by policy the guest returns", entry: "op-1", results: refused, want: map[string]problem.Problem{}},
		{name: "a success", entry: "op-1", results: ok, want: map[string]problem.Problem{}},
		{name: "a closed operation is ignored", entry: "op-1", failure: trapped, leaseErr: problem.New(problem.Conflict, "closed"), want: map[string]problem.Problem{"op-1": crashed}},
		{name: "another lapse failure is joined", entry: "op-1", failure: trapped, leaseErr: errLapseStore, want: map[string]problem.Problem{"op-1": crashed}, joined: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type exportCase struct {
	name string
	call func(
		exports exporter.Exports,
		built model.Context,
	) error
	want int
}

func (c exportCase) check(
	t *testing.T,
) {
	lease := &recordingLease{lapsed: map[string]problem.Problem{}}
	instance := &fakeInstance{err: fault.ErrFailed}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, lease, "git", "Demo")
	built := userContext(t)
	built.Operation = "op-1"

	err := c.call(exports, built)

	require.ErrorIs(t, err, fault.ErrFailed)
	require.Len(t, lease.lapsed, c.want)
}

func prepareExport(
	exports exporter.Exports,
	built model.Context,
) error {
	_, err := exports.Prepare(context.Background(), "a", built, "{}")
	return err
}

func onEventExport(
	exports exporter.Exports,
	built model.Context,
) error {
	return exports.OnEvent(context.Background(), "id", "name", "{}", built)
}

func activateExport(
	exports exporter.Exports,
	built model.Context,
) error {
	return exports.Activate(context.Background(), built)
}

func serveExport(
	exports exporter.Exports,
	built model.Context,
) error {
	_, err := exports.Serve(context.Background(), "iface", "fn", "{}", built)
	return err
}

func mcpExport(
	exports exporter.Exports,
	built model.Context,
) error {
	_, err := exports.McpCall(context.Background(), "tool", "{}", built)
	return err
}

func slotExport(
	exports exporter.Exports,
	built model.Context,
) error {
	_, err := exports.Slot(context.Background(), "surface", []model.Context{built})
	return err
}

func deactivateExport(
	exports exporter.Exports,
	_ model.Context,
) error {
	return exports.Deactivate(context.Background())
}

func TestEveryExportWithCallStateLapses(t *testing.T) {
	tests := []exportCase{
		{name: "prepare", call: prepareExport, want: 1},
		{name: "on-event", call: onEventExport, want: 1},
		{name: "activate", call: activateExport, want: 1},
		{name: "serve", call: serveExport, want: 1},
		{name: "mcp-call", call: mcpExport, want: 1},
		{name: "slot has no operation", call: slotExport},
		{name: "deactivate has no operation", call: deactivateExport},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
