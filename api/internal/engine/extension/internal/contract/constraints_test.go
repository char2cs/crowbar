package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type memoryFolders struct {
	owned   []folder.Folder
	failure error
	asked   []string
}

func (m *memoryFolders) List(
	_ context.Context,
	extension domain.ExtensionID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	m.asked = append(m.asked, extension.String()+"@"+spaceID)
	return m.owned, m.failure
}

type fakeCover struct {
	paths   map[string]bool
	failure error
	asked   []string
}

func (f *fakeCover) Covers(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	path string,
) (
	covered bool,
	err error,
) {
	f.asked = append(f.asked, path)
	return f.paths[path], f.failure
}

type memoryConstraints struct {
	rules map[string][]constraint.Rule
}

func (m *memoryConstraints) Set(
	_ context.Context,
	extension string,
	folder string,
	rules []constraint.Rule,
) error {
	m.rules[extension+"/"+folder] = rules
	return nil
}

func (m *memoryConstraints) Clear(
	_ context.Context,
	extension string,
	folder string,
) error {
	delete(m.rules, extension+"/"+folder)
	return nil
}

type constraintRig struct {
	store   *memoryConstraints
	folders *memoryFolders
	cover   *fakeCover
	imports *contract.Constraints
}

func newConstraintRig() (
	rig *constraintRig,
) {
	rig = &constraintRig{
		store: &memoryConstraints{rules: map[string][]constraint.Rule{}},
		folders: &memoryFolders{owned: []folder.Folder{
			{ID: "wt-1", Path: "/home/u/.crowbar/spaces/s/git/feat"},
			{ID: "repo-1"},
		}},
		cover: &fakeCover{paths: map[string]bool{"/home/u/.crowbar/spaces/s/git/feat": true}},
	}
	rig.imports = contract.NewConstraints(owner, contract.ConstraintsPorts{Store: rig.store, Folders: rig.folders, Cover: rig.cover})
	return rig
}

func denyWrite() wit.Constraint {
	return wit.Constraint{On: wit.ConstrainedOpFileWrite, Effect: wit.EffectDeny, Reason: "locked"}
}

func TestConstraintsSet(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		target wit.Target
		rules  []wit.Constraint
		want   wit.Error
		stored []constraint.Rule
	}{
		{
			name:   "a move deny on an owned folder is stored",
			open:   callContext,
			target: wit.TargetFolder{Value: "repo-1"},
			rules:  []wit.Constraint{{On: wit.ConstrainedOpMove, Effect: wit.EffectDeny, Reason: "locked"}},
			stored: []constraint.Rule{{On: constraint.Move, Effect: constraint.Deny, Reason: "locked"}},
		},
		{
			name:   "a run move carries its action",
			open:   callContext,
			target: wit.TargetFolder{Value: "repo-1"},
			rules:  []wit.Constraint{{On: wit.ConstrainedOpMove, Effect: wit.EffectRun, Reason: "reparent", Then: ptr("git.reparent")}},
			stored: []constraint.Rule{{On: constraint.Move, Effect: constraint.Run, Reason: "reparent", Then: "git.reparent"}},
		},
		{
			name:   "a file-write deny on an allocated path is stored",
			open:   callContext,
			target: wit.TargetFolder{Value: "wt-1"},
			rules:  []wit.Constraint{denyWrite()},
			stored: []constraint.Rule{{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "locked"}},
		},
		{
			name:   "a file-write deny on a path nothing covers is refused",
			open:   callContext,
			target: wit.TargetFolder{Value: "repo-1"},
			rules:  []wit.Constraint{denyWrite()},
			want:   wit.ErrorDenied{Value: wit.DenialRefused{Value: "file-write deny needs an allocated path or an approved fs grant"}},
		},
		{
			name:   "a folder the extension does not own is invalid",
			open:   callContext,
			target: wit.TargetFolder{Value: "user-folder"},
			rules:  []wit.Constraint{denyWrite()},
			want:   wit.ErrorInvalid{Value: "folder user-folder is not owned by git"},
		},
		{
			name:   "a target that is not a folder is invalid",
			open:   callContext,
			target: wit.TargetThread{Value: "t1"},
			rules:  []wit.Constraint{denyWrite()},
			want:   wit.ErrorInvalid{Value: "constraints apply to folder targets only"},
		},
		{
			name:   "outside a call it fails",
			open:   context.Background,
			target: wit.TargetFolder{Value: "wt-1"},
			rules:  []wit.Constraint{denyWrite()},
			want:   wit.ErrorFailed{Value: "the call has no context"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Set(tt.open(), tt.target, tt.rules)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.stored, storedRules(rig, tt.target))
		})
	}
}

func storedRules(
	rig *constraintRig,
	target wit.Target,
) []constraint.Rule {
	named, isFolder := target.(wit.TargetFolder)
	if !isFolder {
		return nil
	}
	return rig.store.rules["git/"+named.Value]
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
			rig := newConstraintRig()
			rig.cover.paths["/work"] = tt.covered

			result, err := rig.imports.Set(callContext(), wit.TargetFolder{Value: "repo-1"}, []wit.Constraint{denyWrite()})

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, []string{"/work"}, rig.cover.asked)
		})
	}
}

func TestConstraintsSetSurfacesPortFailures(t *testing.T) {
	boom := errors.New("disk")
	tests := []struct {
		name      string
		breakPort func(rig *constraintRig)
	}{
		{name: "folder listing", breakPort: func(rig *constraintRig) { rig.folders.failure = boom }},
		{name: "grant lookup", breakPort: func(rig *constraintRig) { rig.cover.failure = boom }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()
			tt.breakPort(rig)

			result, err := rig.imports.Set(callContext(), wit.TargetFolder{Value: "wt-1"}, []wit.Constraint{denyWrite()})

			require.NoError(t, err)
			require.IsType(t, wit.ErrorFailed{}, result.Err)
		})
	}
}

func TestConstraintsClear(t *testing.T) {
	tests := []struct {
		name   string
		target wit.Target
		failed bool
		left   int
	}{
		{name: "drops the folder's list", target: wit.TargetFolder{Value: "wt-1"}, left: 1},
		{name: "a foreign folder is invalid", target: wit.TargetFolder{Value: "user-folder"}, failed: true, left: 2},
		{name: "a non folder target is invalid", target: wit.TargetSpace{Value: "s"}, failed: true, left: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()
			rig.store.rules["git/wt-1"] = []constraint.Rule{{On: constraint.Move, Effect: constraint.Deny, Reason: "x"}}
			rig.store.rules["git/repo-1"] = []constraint.Rule{{On: constraint.Move, Effect: constraint.Deny, Reason: "y"}}

			result, err := rig.imports.Clear(callContext(), tt.target)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.store.rules, tt.left)
		})
	}
}
