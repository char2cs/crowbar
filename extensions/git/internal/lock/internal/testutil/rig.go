package testutil

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

const (
	badgesSurface  = "row.badges"
	ActionsSurface = "row.actions"
	OwnerKey       = "owner-1"
	FolderID       = "folder-1"
)

type storageAdapter struct {
	storage *fake.Storage
}

func (a storageAdapter) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return scope.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (a storageAdapter) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := a.storage.Set(key, value, &ifRevision)
	var failure fake.Error
	if !errors.As(err, &failure) || failure.Kind != fake.KindConflict {
		return err
	}
	return veto.ConflictError{Revision: failure.Revision}
}

type badgesAdapter struct {
	decorations *fake.Decorations
}

func (a badgesAdapter) Set(
	folder string,
	items []badge.Badge,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, fake.Decoration{Badge: &fake.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(folder), badgesSurface, shown)
}

func (a badgesAdapter) Clear(folder string) error {
	return a.decorations.Clear(FolderTarget(folder), badgesSurface)
}

type actionsAdapter struct {
	decorations *fake.Decorations
}

func (a actionsAdapter) Get(folder string) (states []action.State) {
	for _, shown := range a.decorations.Get(FolderTarget(folder), ActionsSurface) {
		for _, actionValue := range shown.Actions {
			states = append(states, action.State{ID: actionValue.ID, Enabled: actionValue.Enabled})
		}
	}
	return states
}

func (a actionsAdapter) Set(
	folder string,
	items []action.State,
) error {
	var states []fake.ActionState
	for _, item := range items {
		states = append(states, fake.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(FolderTarget(folder), ActionsSurface, []fake.Decoration{{Actions: states}})
}

type constraintsAdapter struct {
	constraints *fake.Constraints
}

func (a constraintsAdapter) Set(
	folder string,
	rules []rule.Rule,
) error {
	var pushed []fake.Constraint
	for _, rule := range rules {
		pushed = append(pushed, hostRule(rule))
	}
	err := a.constraints.Set(FolderTarget(folder), pushed)
	var failure fake.Error
	if !errors.As(err, &failure) || failure.Kind != fake.KindDeniedRefused {
		return err
	}
	return veto.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(rule rule.Rule) (pushed fake.Constraint) {
	pushed = fake.Constraint{On: string(rule.On), Effect: string(rule.Effect), Reason: rule.Reason}
	if rule.Then != "" {
		then := rule.Then
		pushed.Then = &then
	}
	return pushed
}

func FolderTarget(id string) fake.Target {
	return fake.Target{Kind: fake.TargetFolder, ID: id}
}

type rig struct {
	Host    *fake.Host
	Service *lock.Service
}

func NewRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	service := lock.New(keeper.Deps{
		Store:       storageAdapter{storage: host.Storage},
		Badges:      badgesAdapter{decorations: host.Decorations},
		Actions:     actionsAdapter{decorations: host.Decorations},
		Constraints: constraintsAdapter{constraints: host.Constraints},
	})
	return &rig{Host: host, Service: service}
}

func (r *rig) Badges() []fake.Decoration {
	return r.Host.Decorations.Get(FolderTarget(FolderID), badgesSurface)
}

func (r *rig) ActionIDs() (ids []string) {
	for _, shown := range r.Host.Decorations.Get(FolderTarget(FolderID), ActionsSurface) {
		for _, action := range shown.Actions {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (r *rig) Rules() []fake.Constraint {
	return r.Host.Constraints.Rules(FolderTarget(FolderID))
}

func (r *rig) Stored() string {
	entry, _, _ := r.Host.Storage.Get("locks/" + OwnerKey)
	return string(entry.Value)
}

func Worktree() site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: scope.KindWorktree}
}

func OfKind(kind scope.Kind) site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: kind}
}

func ReparentRule() fake.Constraint {
	then := "git.reparent"
	return fake.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() fake.Constraint {
	return fake.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func LockBadge() []fake.Decoration {
	icon := "lock-fill"
	return []fake.Decoration{{Badge: &fake.Badge{Icon: &icon, Lead: true}}}
}

func RequireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func RequireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func RequireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error %v is not %T", err, target)
	}
	return target
}

func Protect(service *lock.Service) error {
	return service.SyncProtected(Worktree())
}

func Unlock(service *lock.Service) error {
	return service.Unlock(Worktree())
}
