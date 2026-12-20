package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestServiceRetryNeedsTheFolderToRepair(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	_, err := r.Service.Retry(invocation.Call{SpaceID: "space-1"}, "")
	rig.RequireKind(t, err, problem.KindInvalid)
}

type serviceSlotOfAPlaceholderIsEmptyCase struct {
	name      string
	key       string
	wantItems int
}

func TestServiceSlotOfAPlaceholderIsEmpty(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	cases := []serviceSlotOfAPlaceholderIsEmptyCase{
		{name: "repo row", key: r.RepoKey(), wantItems: 1},
		{name: "placeholder row", key: vcs.RepoPrefix + r.Repo.Dir() + vcs.BranchMark + "main", wantItems: 0},
		{name: "unowned row", key: "user:folder", wantItems: 0},
	}
	verify := func(
		t *testing.T,
		tc serviceSlotOfAPlaceholderIsEmptyCase,
	) {
		items, err := r.Slot(invocation.Call{FolderKey: tc.key})
		if err != nil {
			t.Fatalf("slot: %v", err)
		}
		rig.RequireEqual(t, len(items), tc.wantItems)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}
