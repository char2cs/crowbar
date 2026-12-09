package lock_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

const (
	badgesSurface  = "row.badges"
	actionsSurface = "row.actions"
	ownerKey       = "owner-1"
	folderID       = "folder-1"
)

type storageAdapter struct {
	storage *fake.Storage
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
	var failure fake.Error
	if !errors.As(err, &failure) || failure.Kind != fake.KindConflict {
		return err
	}
	return lock.ConflictError{Revision: failure.Revision}
}

type badgesAdapter struct {
	decorations *fake.Decorations
}

func (a badgesAdapter) Set(
	folder string,
	items []lock.Badge,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, fake.Decoration{Badge: &fake.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(folderTarget(folder), badgesSurface, shown)
}

func (a badgesAdapter) Clear(folder string) error {
	return a.decorations.Clear(folderTarget(folder), badgesSurface)
}

type actionsAdapter struct {
	decorations *fake.Decorations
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
	var states []fake.ActionState
	for _, item := range items {
		states = append(states, fake.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(folderTarget(folder), actionsSurface, []fake.Decoration{{Actions: states}})
}

type constraintsAdapter struct {
	constraints *fake.Constraints
}

func (a constraintsAdapter) Set(
	folder string,
	rules []lock.Rule,
) error {
	var pushed []fake.Constraint
	for _, rule := range rules {
		pushed = append(pushed, hostRule(rule))
	}
	err := a.constraints.Set(folderTarget(folder), pushed)
	var failure fake.Error
	if !errors.As(err, &failure) || failure.Kind != fake.KindDeniedRefused {
		return err
	}
	return lock.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(rule lock.Rule) fake.Constraint {
	pushed := fake.Constraint{On: string(rule.On), Effect: string(rule.Effect), Reason: rule.Reason}
	if rule.Then != "" {
		then := rule.Then
		pushed.Then = &then
	}
	return pushed
}

func folderTarget(id string) fake.Target {
	return fake.Target{Kind: fake.TargetFolder, ID: id}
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

func (r *rig) badges() []fake.Decoration {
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

func (r *rig) rules() []fake.Constraint {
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

func reparentRule() fake.Constraint {
	then := "git.reparent"
	return fake.Constraint{On: "move", Effect: "run", Then: &then}
}

func denyRule() fake.Constraint {
	return fake.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func lockBadge() []fake.Decoration {
	icon := "lock-fill"
	return []fake.Decoration{{Badge: &fake.Badge{Icon: &icon, Lead: true}}}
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

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.rules(), []fake.Constraint{reparentRule(), denyRule()})
	requireEqual(t, r.actionIDs(), []string{"git.unlock"})
	requireEqual(t, r.stored(), `{"lockOverride":true}`)
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.Unlock(worktree()))
	requireEqual(t, len(r.badges()), 0)
	requireEqual(t, r.rules(), []fake.Constraint{reparentRule()})
	requireEqual(t, r.actionIDs(), []string{"git.lock"})
	requireEqual(t, r.stored(), `{"lockOverride":false}`)
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := newRig(t)
	other := []fake.Decoration{{Actions: []fake.ActionState{{ID: "git.retry", Enabled: true}}}}
	requireNoError(t, r.host.Decorations.Set(folderTarget(folderID), actionsSurface, other))
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.Unlock(worktree()))
	requireEqual(t, r.actionIDs(), []string{"git.retry", "git.lock"})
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
	steps      []syncStep
	wantLocked bool
	wantStored string
}

type syncStep struct {
	protected bool
	override  func(*lock.Service) error
}

func (c syncCase) run(t *testing.T) {
	r := newRig(t)
	for _, step := range c.steps {
		if step.override != nil {
			requireNoError(t, step.override(r.service))
		}
		requireNoError(t, r.service.Sync(worktree(), step.protected))
	}
	requireEqual(t, len(r.badges()) == 1, c.wantLocked)
	requireEqual(t, r.stored(), c.wantStored)
}

func unlockOverride(service *lock.Service) error {
	return service.Unlock(worktree())
}

func TestSyncWritesProtectionAsAnOverrideThatOutlivesIt(t *testing.T) {
	cases := []syncCase{
		{name: "not protected", steps: []syncStep{{}}, wantLocked: false, wantStored: ""},
		{name: "protected", steps: []syncStep{{protected: true}}, wantLocked: true, wantStored: `{"lockOverride":true}`},
		{
			name:       "protection lifted",
			steps:      []syncStep{{protected: true}, {protected: false}},
			wantLocked: true,
			wantStored: `{"lockOverride":true}`,
		},
		{
			name:       "user unlock wins over protection",
			steps:      []syncStep{{protected: true, override: unlockOverride}},
			wantLocked: false,
			wantStored: `{"lockOverride":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Sync(ofKind(lock.KindPlaceholder), true))
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.rules(), []fake.Constraint{reparentRule(), denyRule()})
	requireEqual(t, len(r.actionIDs()), 0)
}

func TestSyncLeavesRepoRowsAlone(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Sync(ofKind(lock.KindRepo), true))
	requireEqual(t, len(r.badges()), 0)
	requireEqual(t, len(r.rules()), 0)
	requireEqual(t, r.stored(), "")
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fake.CallConstraintsSet, fake.NewError(fake.KindDeniedRefused, "fs grant"), 1)
	requireNoError(t, r.service.Lock(worktree()))
	requireEqual(t, r.rules(), []fake.Constraint{reparentRule()})
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.actionIDs(), []string{"git.unlock"})
}

func TestHostFailuresSurface(t *testing.T) {
	cases := []struct {
		name string
		call fake.CallName
	}{
		{name: "badge", call: fake.CallDecorationsSet},
		{name: "constraint", call: fake.CallConstraintsSet},
		{name: "storage", call: fake.CallStorageSet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.host.Faults.Inject(tc.call, fake.NewError(fake.KindFailed, "boom"), 1)
			if err := r.service.Lock(worktree()); err == nil {
				t.Fatal("expected the host failure to surface")
			}
		})
	}
}
