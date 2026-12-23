package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type recorder struct {
	kind     string
	label    string
	folder   *string
	saved    []string
	outcomes []witoperations.Outcome
	failure  *types.Error
}

func (r *recorder) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Release: handover.Free,
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			if r.failure != nil {
				return cm.Err[startResult](*r.failure)
			}
			r.kind, r.label = kind, label
			if held := folder.Some(); held != nil {
				key := string(*held)
				r.folder = &key
			}
			return cm.OK[startResult](witoperations.Operation(1))
		},
		ID: func(handle witoperations.Operation) string { return "op-1" },
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			r.saved = append(r.saved, string(state))
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			r.outcomes = append(r.outcomes, outcome)
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {},
	}
}

func TestOperationsStartOnTheFolder(t *testing.T) {
	source := &recorder{}
	deps := wire.NewDeps(wire.Ports{Operations: hostoperation.New(source.imports())})
	if _, err := deps.Operations.Start("git.discard", "Discard worktree", "repo:/r/wt:/w"); err != nil {
		t.Fatalf("start: %v", err)
	}
	if source.kind != "git.discard" || source.label != "Discard worktree" {
		t.Fatalf("started %q %q", source.kind, source.label)
	}
	if source.folder == nil || *source.folder != "repo:/r/wt:/w" {
		t.Fatalf("folder = %v", source.folder)
	}
}

func TestOperationsStartFailure(t *testing.T) {
	unavailable := types.ErrorUnavailable("down")
	source := &recorder{failure: &unavailable}
	deps := wire.NewDeps(wire.Ports{Operations: hostoperation.New(source.imports())})
	started, err := deps.Operations.Start("git.discard", "Discard worktree", "f")
	if err == nil || started != nil {
		t.Fatalf("start = (%v, %v), want an error", started, err)
	}
}
