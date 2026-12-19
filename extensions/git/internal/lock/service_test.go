package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

type refusedKindCase struct {
	name   string
	kind   scope.Kind
	reason string
}

func (c refusedKindCase) run(t *testing.T) {
	r := testutil.NewRig(t)
	for _, change := range []func(site.Folder) error{r.Service.Lock, r.Service.Unlock} {
		refused := testutil.RequireAs[veto.RefusedError](t, change(testutil.OfKind(c.kind)))
		testutil.RequireEqual(t, refused.Reason, c.reason)
	}
	testutil.RequireEqual(t, r.Stored(), "")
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
	steps      []func(*lock.Service) error
	wantLocked bool
	wantStored string
}

func (c syncCase) run(t *testing.T) {
	r := testutil.NewRig(t)
	for _, step := range c.steps {
		testutil.RequireNoError(t, step(r.Service))
	}
	testutil.RequireEqual(t, len(r.Badges()) == 1, c.wantLocked)
	testutil.RequireEqual(t, r.Stored(), c.wantStored)
}

func lift(service *lock.Service) error {
	return service.SyncUnprotected(testutil.Worktree())
}

func TestSyncWritesProtectionAsAnOverrideThatOutlivesIt(t *testing.T) {
	locked := `{"lockOverride":true}`
	cases := []syncCase{
		{name: "not protected", steps: []func(*lock.Service) error{lift}, wantLocked: false, wantStored: ""},
		{name: "protected", steps: []func(*lock.Service) error{testutil.Protect}, wantLocked: true, wantStored: locked},
		{name: "protection lifted", steps: []func(*lock.Service) error{testutil.Protect, lift}, wantLocked: true, wantStored: locked},
		{
			name:       "user unlock wins over protection",
			steps:      []func(*lock.Service) error{testutil.Unlock, testutil.Protect},
			wantLocked: false,
			wantStored: `{"lockOverride":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSyncLeavesRepoRowsAlone(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.SyncProtected(testutil.OfKind(scope.KindRepo)))
	testutil.RequireNoError(t, r.Service.SyncUnprotected(testutil.OfKind(scope.KindRepo)))
	testutil.RequireEqual(t, len(r.Badges()), 0)
	testutil.RequireEqual(t, len(r.Rules()), 0)
	testutil.RequireEqual(t, r.Stored(), "")
}
