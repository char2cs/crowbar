package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type refusedKindCase struct {
	name   string
	kind   scope.Kind
	reason string
}

func (c refusedKindCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	for _, change := range []func(site.Folder) error{r.Service.Lock, r.Service.Unlock} {
		refused := rootfix.RequireAs[veto.RefusedError](t, change(rootfix.OfKind(c.kind)))
		rootfix.RequireEqual(t, refused.Reason, c.reason)
	}
	rootfix.RequireEqual(t, r.Stored(), "")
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
	r := rootfix.NewRig(t)
	for _, step := range c.steps {
		rootfix.RequireNoError(t, step(r.Service))
	}
	rootfix.RequireEqual(t, len(r.Badges()) == 1, c.wantLocked)
	rootfix.RequireEqual(t, r.Stored(), c.wantStored)
}

func lift(service *lock.Service) error {
	return service.SyncUnprotected(rootfix.Worktree())
}

func TestSyncWritesProtectionAsAnOverrideThatOutlivesIt(t *testing.T) {
	locked := `{"lockOverride":true}`
	cases := []syncCase{
		{name: "not protected", steps: []func(*lock.Service) error{lift}, wantLocked: false, wantStored: ""},
		{name: "protected", steps: []func(*lock.Service) error{rootfix.Protect}, wantLocked: true, wantStored: locked},
		{name: "protection lifted", steps: []func(*lock.Service) error{rootfix.Protect, lift}, wantLocked: true, wantStored: locked},
		{
			name:       "user unlock wins over protection",
			steps:      []func(*lock.Service) error{rootfix.Unlock, rootfix.Protect},
			wantLocked: false,
			wantStored: `{"lockOverride":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSyncLeavesRepoRowsAlone(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.SyncProtected(rootfix.OfKind(scope.KindRepo)))
	rootfix.RequireNoError(t, r.Service.SyncUnprotected(rootfix.OfKind(scope.KindRepo)))
	rootfix.RequireEqual(t, len(r.Badges()), 0)
	rootfix.RequireEqual(t, len(r.Rules()), 0)
	rootfix.RequireEqual(t, r.Stored(), "")
}
