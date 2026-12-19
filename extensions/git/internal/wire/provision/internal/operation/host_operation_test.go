package operation_test

import (
	"testing"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
	"go.bytecodealliance.org/cm"
)

type finishCase struct {
	name string
	run  func(operation provision.Operation) error
	want domainoperation.Outcome
}

func (c finishCase) check(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	operation, err := wire.NewDeps(wire.Ports{Operations: operationPort(host)}).Operations.Start("git.worktree-add", "Creating", nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	operation.SaveState("{}")
	if err = c.run(operation); err != nil {
		t.Fatalf("finish: %v", err)
	}
	started := host.Operations.Started()[0]
	state, saved := started.SavedState()
	outcome, finished := started.Result()
	if !saved || state != "{}" {
		t.Fatalf("state = %q saved %v", state, saved)
	}
	if !finished || outcome != c.want {
		t.Fatalf("outcome = %+v finished %v, want %+v", outcome, finished, c.want)
	}
}

func TestHostOperationFinishesWithTheOutcome(t *testing.T) {
	cases := []finishCase{
		{name: "succeed", run: func(o provision.Operation) error { return o.Succeed() }, want: domainoperation.Outcome{Succeeded: true}},
		{name: "fail", run: func(o provision.Operation) error { return o.Fail("no space") }, want: domainoperation.Outcome{Text: "no space"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func operationPort(host *fake.Host) *hostoperation.Port {
	return hostoperation.New(hostoperation.Imports{
		Start: func(
			kind string,
			label string,
			scope cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			var key *string
			if held := scope.Some(); held != nil {
				text := string(*held)
				key = &text
			}
			if _, err := host.Operations.Start(kind, label, key, thread.Some()); err != nil {
				return cm.Err[startResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[startResult](witoperations.Operation(len(host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return host.Operations.Started()[int(handle)-1].ID()
		},
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			host.Operations.Started()[int(handle)-1].SaveState(string(state))
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			finished := domainoperation.Outcome{Succeeded: outcome.Failed() == nil}
			if failed := outcome.Failed(); failed != nil {
				finished.Text = *failed
			}
			if err := host.Operations.Started()[int(handle)-1].Finish(finished); err != nil {
				return cm.Err[unitResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	})
}

type startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

type unitResult = cm.Result[types.Error, struct{}, types.Error]
