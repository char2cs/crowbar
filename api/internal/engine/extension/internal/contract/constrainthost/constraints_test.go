package constrainthost_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	witconstraints "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/constraints"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type memoryFolders struct {
	owned   []folder.Folder
	failure error
	asked   []string
}

func (m *memoryFolders) List(
	_ context.Context,
	owner extension.ID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	m.asked = append(m.asked, owner.String()+"@"+spaceID)
	return m.owned, m.failure
}

type fakeCover struct {
	paths   map[string]bool
	failure error
	asked   []string
}

func (f *fakeCover) Covers(
	_ context.Context,
	_ extension.ID,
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
	owner string,
	held string,
	rules []constraint.Rule,
) error {
	m.rules[owner+"/"+held] = rules
	return nil
}

func (m *memoryConstraints) Clear(
	_ context.Context,
	owner string,
	held string,
) error {
	delete(m.rules, owner+"/"+held)
	return nil
}

type listedOps []string

func (l listedOps) Constrains(
	_ extension.ID,
	op string,
) bool {
	return slices.Contains(l, op)
}

type constraintRig struct {
	store    *memoryConstraints
	folders  *memoryFolders
	cover    *fakeCover
	imports  witconstraints.Host
	declared listedOps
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
		cover:    &fakeCover{paths: map[string]bool{"/home/u/.crowbar/spaces/s/git/feat": true}},
		declared: listedOps{"move", "file-write"},
	}
	rig.imports = constrainthost.New(owner, constraintport.ConstraintsPorts{Store: rig.store, Folders: rig.folders, Cover: rig.cover, Declared: rig.declared})
	return rig
}

func denyWrite() wittypes.Constraint {
	return wittypes.Constraint{On: wittypes.ConstrainedOpFileWrite, Effect: wittypes.EffectDeny, Reason: "locked"}
}

func TestConstraintsSet(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		target wittypes.Target
		rules  []wittypes.Constraint
		want   wittypes.Error
		stored []constraint.Rule
	}{
		{
			name:   "a move deny on an owned folder is stored",
			open:   callContext,
			target: wittypes.TargetFolder{Value: "repo-1"},
			rules:  []wittypes.Constraint{{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "locked"}},
			stored: []constraint.Rule{{On: constraint.Move, Effect: constraint.Deny, Reason: "locked"}},
		},
		{
			name:   "a run move carries its action",
			open:   callContext,
			target: wittypes.TargetFolder{Value: "repo-1"},
			rules:  []wittypes.Constraint{{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectRun, Reason: "reparent", Then: ptr("git.reparent")}},
			stored: []constraint.Rule{{On: constraint.Move, Effect: constraint.Run, Reason: "reparent", Then: "git.reparent"}},
		},
		{
			name:   "a file-write deny on an allocated path is stored",
			open:   callContext,
			target: wittypes.TargetFolder{Value: "wt-1"},
			rules:  []wittypes.Constraint{denyWrite()},
			stored: []constraint.Rule{{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "locked"}},
		},
		{
			name:   "a file-write deny on a path nothing covers is refused",
			open:   callContext,
			target: wittypes.TargetFolder{Value: "repo-1"},
			rules:  []wittypes.Constraint{denyWrite()},
			want:   wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "file-write deny needs an allocated path or an approved fs grant"}},
		},
		{
			name:   "a folder the extension does not own is invalid",
			open:   callContext,
			target: wittypes.TargetFolder{Value: "user-folder"},
			rules:  []wittypes.Constraint{denyWrite()},
			want:   wittypes.ErrorInvalid{Value: "folder user-folder is not owned by git"},
		},
		{
			name:   "a target that is not a folder is invalid",
			open:   callContext,
			target: wittypes.TargetThread{Value: "t1"},
			rules:  []wittypes.Constraint{denyWrite()},
			want:   wittypes.ErrorInvalid{Value: "constraints apply to folder targets only"},
		},
		{
			name:   "outside a call it fails",
			open:   context.Background,
			target: wittypes.TargetFolder{Value: "wt-1"},
			rules:  []wittypes.Constraint{denyWrite()},
			want:   wittypes.ErrorFailed{Value: "the call has no context"},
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

func TestConstraintsSetRefusesUndeclaredOps(t *testing.T) {
	refused := func(op string) wittypes.Error {
		return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: op + " is not listed in contributes.constraints"}}
	}
	move := wittypes.Constraint{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "locked"}
	tests := []struct {
		name     string
		declared listedOps
		rules    []wittypes.Constraint
		want     wittypes.Error
	}{
		{name: "an undeclared move", declared: listedOps{"file-write"}, rules: []wittypes.Constraint{move}, want: refused("move")},
		{name: "an undeclared file write", declared: listedOps{"move"}, rules: []wittypes.Constraint{denyWrite()}, want: refused("file-write")},
		{name: "one undeclared rule refuses the whole set", declared: listedOps{"move"}, rules: []wittypes.Constraint{move, denyWrite()}, want: refused("file-write")},
		{name: "a declared move", declared: listedOps{"move"}, rules: []wittypes.Constraint{move}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()
			rig.declared = tt.declared
			rig.imports = constrainthost.New(owner, constraintport.ConstraintsPorts{Store: rig.store, Folders: rig.folders, Cover: rig.cover, Declared: rig.declared})

			result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "wt-1"}, tt.rules)

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.want == nil, len(rig.store.rules) > 0)
		})
	}
}

func storedRules(
	rig *constraintRig,
	target wittypes.Target,
) []constraint.Rule {
	named, isFolder := target.(wittypes.TargetFolder)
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

			result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, []wittypes.Constraint{denyWrite()})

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

			result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "wt-1"}, []wittypes.Constraint{denyWrite()})

			require.NoError(t, err)
			require.IsType(t, wittypes.ErrorFailed{}, result.Err)
		})
	}
}

func TestConstraintsClear(t *testing.T) {
	tests := []struct {
		name   string
		target wittypes.Target
		failed bool
		left   int
	}{
		{name: "drops the folder's list", target: wittypes.TargetFolder{Value: "wt-1"}, left: 1},
		{name: "a foreign folder is invalid", target: wittypes.TargetFolder{Value: "user-folder"}, failed: true, left: 2},
		{name: "a non folder target is invalid", target: wittypes.TargetSpace{Value: "s"}, failed: true, left: 2},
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

func TestConstraintsOwnershipAsksTheOwnersFoldersInTheCallsSpace(t *testing.T) {
	tests := []struct {
		name   string
		target string
		failed bool
	}{
		{name: "an owned folder", target: "repo-1"},
		{name: "an unknown folder", target: "nope", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Clear(callContext(), wittypes.TargetFolder{Value: tt.target})

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, []string{"git@space-1"}, rig.folders.asked)
		})
	}
}

func (m *memoryFolders) ByKey(
	ctx context.Context,
	owner extension.ID,
	space string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := m.List(ctx, owner, space)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (m *memoryFolders) ByID(
	ctx context.Context,
	owner extension.ID,
	space string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := m.List(ctx, owner, space)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}
