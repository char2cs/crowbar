package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

type refusedKindCase struct {
	name   string
	kind   scope.Kind
	reason string
}

func (c refusedKindCase) run(t *testing.T) {
	r := lockhost.New(t)
	for _, change := range []func(site.Folder) error{r.Service().Lock, r.Service().Unlock} {
		refused := assertion.RequireAs[veto.RefusedError](t, change(lockhost.OfKind(c.kind)))
		assertion.RequireEqual(t, refused.Reason, c.reason)
	}
	assertion.RequireEqual(t, r.Stored(), "")
}

func TestLockAndUnlockRefuseRowsWithoutABranchOfTheirOwn(t *testing.T) {
	cases := []refusedKindCase{
		{name: "repo", kind: scope.KindRepo, reason: "The project's home checkout has no branch to lock."},
		{
			name:   "placeholder",
			kind:   scope.KindPlaceholder,
			reason: "This branch has no worktree of its own, so it can't be locked or unlocked.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type syncCase struct {
	name       string
	steps      []func(lock.Service) error
	wantLocked bool
	wantStored string
}

func (c syncCase) run(t *testing.T) {
	r := lockhost.New(t)
	for _, step := range c.steps {
		assertion.RequireNoError(t, step(r.Service()))
	}
	assertion.RequireEqual(t, len(r.Badges()) == 1, c.wantLocked)
	assertion.RequireEqual(t, r.Stored(), c.wantStored)
}

func lift(service lock.Service) error {
	return service.SyncUnprotected(lockhost.Worktree())
}

func TestSyncWritesProtectionAsAnOverrideThatOutlivesIt(t *testing.T) {
	locked := `{"lockOverride":true}`
	cases := []syncCase{
		{name: "not protected", steps: []func(lock.Service) error{lift}, wantLocked: false, wantStored: ""},
		{name: "protected", steps: []func(lock.Service) error{lockhost.Protect}, wantLocked: true, wantStored: locked},
		{name: "protection lifted", steps: []func(lock.Service) error{lockhost.Protect, lift}, wantLocked: true, wantStored: locked},
		{
			name:       "user unlock wins over protection",
			steps:      []func(lock.Service) error{lockhost.Unlock, lockhost.Protect},
			wantLocked: false,
			wantStored: `{"lockOverride":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSyncLeavesRepoRowsAlone(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().SyncProtected(lockhost.OfKind(scope.KindRepo)))
	assertion.RequireNoError(t, r.Service().SyncUnprotected(lockhost.OfKind(scope.KindRepo)))
	assertion.RequireEqual(t, len(r.Badges()), 0)
	assertion.RequireEqual(t, len(r.Rules()), 0)
	assertion.RequireEqual(t, r.Stored(), "")
}
