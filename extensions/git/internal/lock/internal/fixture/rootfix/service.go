package rootfix

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

const (
	badgesSurface  = "row.badges"
	ActionsSurface = "row.actions"
	OwnerKey       = "owner-1"
	FolderID       = "folder-1"
)

type storageAdapter struct {
	storage *domainstorage.Storage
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
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindConflict {
		return err
	}
	return veto.ConflictError{Revision: failure.Revision}
}

type badgesAdapter struct {
	decorations *decoration.Decorations
}

func (a badgesAdapter) Set(
	folder string,
	items []badge.Badge,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, decoration.Decoration{Badge: &decoration.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(folder), badgesSurface, shown)
}

func (a badgesAdapter) Clear(folder string) error {
	return a.decorations.Clear(FolderTarget(folder), badgesSurface)
}

type actionsAdapter struct {
	decorations *decoration.Decorations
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
	var states []decoration.ActionState
	for _, item := range items {
		states = append(states, decoration.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(FolderTarget(folder), ActionsSurface, []decoration.Decoration{{Actions: states}})
}

type constraintsAdapter struct {
	constraints *constraint.Constraints
}

func (a constraintsAdapter) Set(
	folder string,
	rules []rule.Rule,
) error {
	var pushed []constraint.Constraint
	for _, rule := range rules {
		pushed = append(pushed, hostRule(rule))
	}
	err := a.constraints.Set(FolderTarget(folder), pushed)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindDeniedRefused {
		return err
	}
	return veto.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(rule rule.Rule) (pushed constraint.Constraint) {
	pushed = constraint.Constraint{On: string(rule.On), Effect: string(rule.Effect), Reason: rule.Reason}
	if rule.Then != "" {
		then := rule.Then
		pushed.Then = &then
	}
	return pushed
}

func FolderTarget(id string) view.Target {
	return view.Target{Kind: view.TargetFolder, ID: id}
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

func (r *rig) Badges() []decoration.Decoration {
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

func (r *rig) Rules() []constraint.Constraint {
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

func ReparentRule() constraint.Constraint {
	then := "git.reparent"
	return constraint.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() constraint.Constraint {
	return constraint.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func LockBadge() []decoration.Decoration {
	icon := "lock-fill"
	return []decoration.Decoration{{Badge: &decoration.Badge{Icon: &icon, Lead: true}}}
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
