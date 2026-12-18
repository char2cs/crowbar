package constrainthost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func denyWrite() runtime.Constraint {
	return runtime.Constraint{On: runtime.ConstrainedOpFileWrite, Effect: runtime.EffectDeny, Reason: "locked"}
}

func TestConstraintsSet(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		target runtime.Target
		rules  []runtime.Constraint
		want   runtime.Error
		stored []ruleset.Rule
	}{
		{
			name:   "a move deny on an owned folder is stored",
			open:   storagetest.CallContext,
			target: runtime.TargetFolder{Value: "repo-1"},
			rules:  []runtime.Constraint{{On: runtime.ConstrainedOpMove, Effect: runtime.EffectDeny, Reason: "locked"}},
			stored: []ruleset.Rule{{On: ruleset.Move, Effect: ruleset.Deny, Reason: "locked"}},
		},
		{
			name:   "a run move carries its action",
			open:   storagetest.CallContext,
			target: runtime.TargetFolder{Value: "repo-1"},
			rules:  []runtime.Constraint{{On: runtime.ConstrainedOpMove, Effect: runtime.EffectRun, Reason: "reparent", Then: foldertest.Ptr("git.reparent")}},
			stored: []ruleset.Rule{{On: ruleset.Move, Effect: ruleset.Run, Reason: "reparent", Then: "git.reparent"}},
		},
		{
			name:   "a file-write deny on an allocated path is stored",
			open:   storagetest.CallContext,
			target: runtime.TargetFolder{Value: "wt-1"},
			rules:  []runtime.Constraint{denyWrite()},
			stored: []ruleset.Rule{{On: ruleset.FileWrite, Effect: ruleset.Deny, Reason: "locked"}},
		},
		{
			name:   "a file-write deny on a path nothing covers is refused",
			open:   storagetest.CallContext,
			target: runtime.TargetFolder{Value: "repo-1"},
			rules:  []runtime.Constraint{denyWrite()},
			want:   runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "file-write deny needs an allocated path or an approved fs grant"}},
		},
		{
			name:   "a folder the extension does not own is invalid",
			open:   storagetest.CallContext,
			target: runtime.TargetFolder{Value: "user-folder"},
			rules:  []runtime.Constraint{denyWrite()},
			want:   runtime.ErrorInvalid{Value: "folder user-folder is not owned by git"},
		},
		{
			name:   "a target that is not a folder is invalid",
			open:   storagetest.CallContext,
			target: runtime.TargetThread{Value: "t1"},
			rules:  []runtime.Constraint{denyWrite()},
			want:   runtime.ErrorInvalid{Value: "constraints apply to folder targets only"},
		},
		{
			name:   "outside a call it fails",
			open:   context.Background,
			target: runtime.TargetFolder{Value: "wt-1"},
			rules:  []runtime.Constraint{denyWrite()},
			want:   runtime.ErrorFailed{Value: "the call has no context"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := constrainttest.NewConstraintRig()

			result, err := rig.Imports.Set(tt.open(), tt.target, tt.rules)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.stored, storedRules(rig, tt.target))
		})
	}
}

func storedRules(
	rig *constrainttest.ConstraintRig,
	target runtime.Target,
) []ruleset.Rule {
	named, isFolder := target.(runtime.TargetFolder)
	if !isFolder {
		return nil
	}
	return rig.Store.Rules["git/"+named.Value]
}

func TestConstraintsSetWithoutAPathChecksTheSpaceRoot(t *testing.T) {
	tests := []struct {
		name    string
		covered bool
		failed  bool
	}{
		{name: "the space root is covered", covered: true},
		{name: "the space root is not covered", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := constrainttest.NewConstraintRig()
			rig.Cover.Paths["/work"] = tt.covered

			result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, []runtime.Constraint{denyWrite()})

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, []string{"/work"}, rig.Cover.Asked)
		})
	}
}

func TestConstraintsSetSurfacesPortFailures(t *testing.T) {
	boom := errors.New("disk")
	tests := []struct {
		name      string
		breakPort func(rig *constrainttest.ConstraintRig)
	}{
		{name: "folder listing", breakPort: func(rig *constrainttest.ConstraintRig) { rig.Folders.Failure = boom }},
		{name: "grant lookup", breakPort: func(rig *constrainttest.ConstraintRig) { rig.Cover.Failure = boom }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := constrainttest.NewConstraintRig()
			tt.breakPort(rig)

			result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "wt-1"}, []runtime.Constraint{denyWrite()})

			require.NoError(t, err)
			require.IsType(t, runtime.ErrorFailed{}, result.Err)
		})
	}
}

func TestConstraintsClear(t *testing.T) {
	tests := []struct {
		name   string
		target runtime.Target
		failed bool
		left   int
	}{
		{name: "drops the folder's list", target: runtime.TargetFolder{Value: "wt-1"}, left: 1},
		{name: "a foreign folder is invalid", target: runtime.TargetFolder{Value: "user-folder"}, failed: true, left: 2},
		{name: "a non folder target is invalid", target: runtime.TargetSpace{Value: "s"}, failed: true, left: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := constrainttest.NewConstraintRig()
			rig.Store.Rules["git/wt-1"] = []ruleset.Rule{{On: ruleset.Move, Effect: ruleset.Deny, Reason: "x"}}
			rig.Store.Rules["git/repo-1"] = []ruleset.Rule{{On: ruleset.Move, Effect: ruleset.Deny, Reason: "y"}}

			result, err := rig.Imports.Clear(storagetest.CallContext(), tt.target)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.Store.Rules, tt.left)
		})
	}
}
