package lock_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

const (
	badgesSurface  = "row.badges"
	actionsSurface = "row.actions"
	ownerKey       = "owner-1"
	folderID       = "folder-1"
)

type storageAdapter struct {
	storage *storage.Storage
}

func (a storageAdapter) Get(key string) (
	entry lock.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return lock.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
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
	return lock.ConflictError{Revision: failure.Revision}
}

type badgesAdapter struct {
	decorations *decoration.Decorations
}

func (a badgesAdapter) Set(
	folder string,
	items []lock.Badge,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, decoration.Decoration{Badge: &decoration.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(folderTarget(folder), badgesSurface, shown)
}

func (a badgesAdapter) Clear(folder string) error {
	return a.decorations.Clear(folderTarget(folder), badgesSurface)
}

type actionsAdapter struct {
	decorations *decoration.Decorations
}

func (a actionsAdapter) Get(folder string) (states []lock.ActionState) {
	for _, shown := range a.decorations.Get(folderTarget(folder), actionsSurface) {
		for _, action := range shown.Actions {
			states = append(states, lock.ActionState{ID: action.ID, Enabled: action.Enabled})
		}
	}
	return states
}

func (a actionsAdapter) Set(
	folder string,
	items []lock.ActionState,
) error {
	var states []decoration.ActionState
	for _, item := range items {
		states = append(states, decoration.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(folderTarget(folder), actionsSurface, []decoration.Decoration{{Actions: states}})
}

type constraintsAdapter struct {
	constraints *constraint.Constraints
}

func (a constraintsAdapter) Set(
	folder string,
	rules []lock.Rule,
) error {
	var pushed []constraint.Constraint
	for _, rule := range rules {
		pushed = append(pushed, hostRule(rule))
	}
	err := a.constraints.Set(folderTarget(folder), pushed)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindDeniedRefused {
		return err
	}
	return lock.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(rule lock.Rule) (pushed constraint.Constraint) {
	pushed = constraint.Constraint{On: string(rule.On), Effect: string(rule.Effect), Reason: rule.Reason}
	if rule.Then != "" {
		then := rule.Then
		pushed.Then = &then
	}
	return pushed
}

func folderTarget(id string) view.Target {
	return view.Target{Kind: view.TargetFolder, ID: id}
}

type rig struct {
	host    *fake.Host
	service *lock.Service
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	service := lock.New(lock.Deps{
		Store:       storageAdapter{storage: host.Storage},
		Badges:      badgesAdapter{decorations: host.Decorations},
		Actions:     actionsAdapter{decorations: host.Decorations},
		Constraints: constraintsAdapter{constraints: host.Constraints},
	})
	return &rig{host: host, service: service}
}

func (r *rig) badges() []decoration.Decoration {
	return r.host.Decorations.Get(folderTarget(folderID), badgesSurface)
}

func (r *rig) actionIDs() (ids []string) {
	for _, shown := range r.host.Decorations.Get(folderTarget(folderID), actionsSurface) {
		for _, action := range shown.Actions {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (r *rig) rules() []constraint.Constraint {
	return r.host.Constraints.Rules(folderTarget(folderID))
}

func (r *rig) stored() string {
	entry, _, _ := r.host.Storage.Get("locks/" + ownerKey)
	return string(entry.Value)
}

func worktree() lock.Folder {
	return lock.Folder{ID: folderID, Owner: ownerKey, Kind: lock.KindWorktree}
}

func ofKind(kind lock.Kind) lock.Folder {
	return lock.Folder{ID: folderID, Owner: ownerKey, Kind: kind}
}

func reparentRule() constraint.Constraint {
	then := "git.reparent"
	return constraint.Constraint{On: "move", Effect: "run", Then: &then}
}

func denyRule() constraint.Constraint {
	return constraint.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func lockBadge() []decoration.Decoration {
	icon := "lock-fill"
	return []decoration.Decoration{{Badge: &decoration.Badge{Icon: &icon, Lead: true}}}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func requireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error %v is not %T", err, target)
	}
	return target
}

type refusedKindCase struct {
	name   string
	kind   lock.Kind
	reason string
}

func (c refusedKindCase) run(t *testing.T) {
	r := newRig(t)
	for _, change := range []func(lock.Folder) error{r.service.Lock, r.service.Unlock} {
		refused := requireAs[lock.RefusedError](t, change(ofKind(c.kind)))
		requireEqual(t, refused.Reason, c.reason)
	}
	requireEqual(t, r.stored(), "")
}

func TestLockAndUnlockRefuseRowsWithoutABranchOfTheirOwn(t *testing.T) {
	cases := []refusedKindCase{
		{name: "repo", kind: lock.KindRepo, reason: "The project's home checkout has no branch to lock."},
		{
			name:   "placeholder",
			kind:   lock.KindPlaceholder,
			reason: "This branch has no worktree of its own, so it can't be locked or unlocked.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type syncCase struct {
	name       string
	steps      []func(*lock.Service) error
	wantLocked bool
	wantStored string
}

func (c syncCase) run(t *testing.T) {
	r := newRig(t)
	for _, step := range c.steps {
		requireNoError(t, step(r.service))
	}
	requireEqual(t, len(r.badges()) == 1, c.wantLocked)
	requireEqual(t, r.stored(), c.wantStored)
}

func protect(service *lock.Service) error {
	return service.SyncProtected(worktree())
}

func lift(service *lock.Service) error {
	return service.SyncUnprotected(worktree())
}

func unlock(service *lock.Service) error {
	return service.Unlock(worktree())
}

func TestSyncWritesProtectionAsAnOverrideThatOutlivesIt(t *testing.T) {
	locked := `{"lockOverride":true}`
	cases := []syncCase{
		{name: "not protected", steps: []func(*lock.Service) error{lift}, wantLocked: false, wantStored: ""},
		{name: "protected", steps: []func(*lock.Service) error{protect}, wantLocked: true, wantStored: locked},
		{name: "protection lifted", steps: []func(*lock.Service) error{protect, lift}, wantLocked: true, wantStored: locked},
		{
			name:       "user unlock wins over protection",
			steps:      []func(*lock.Service) error{unlock, protect},
			wantLocked: false,
			wantStored: `{"lockOverride":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSyncLeavesRepoRowsAlone(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.SyncProtected(ofKind(lock.KindRepo)))
	requireNoError(t, r.service.SyncUnprotected(ofKind(lock.KindRepo)))
	requireEqual(t, len(r.badges()), 0)
	requireEqual(t, len(r.rules()), 0)
	requireEqual(t, r.stored(), "")
}
