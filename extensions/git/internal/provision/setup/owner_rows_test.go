package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type ownerAtCase struct {
	name string
	key  string
	want lineage.Owner
}

func (tc ownerAtCase) run(
	rows setup.Rows,
	space string,
) func(t *testing.T) {
	return func(t *testing.T) {
		owner, _, err := rows.OwnerAt(space, tc.key)
		if err != nil {
			t.Fatalf("owner at: %v", err)
		}
		assertion.RequireEqual(t, owner, tc.want)
	}
}

func TestOwnerAtReadsThePathOfABranchRow(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	key, path := r.PlacedBranch()
	rows := setup.NewRows(stubKeys{}, r.Folders)
	empty := ""
	r.Seed(spec.Spec{Key: "repo:/r/branch:empty", Path: &empty})
	cases := []ownerAtCase{
		{name: "with its own folder", key: key, want: lineage.Owner{Kind: lineage.KindWorktree, Root: r.Repo.Dir(), Path: path, Branch: provisionrig.FeatBranch}},
		{name: "without one", key: "repo:/r/branch:held", want: lineage.Owner{Kind: lineage.KindPlaceholder, Root: "/r", Branch: "held"}},
		{name: "with an empty one", key: "repo:/r/branch:empty", want: lineage.Owner{Kind: lineage.KindPlaceholder, Root: "/r", Branch: "empty"}},
		{name: "a repo", key: "repo:/r", want: lineage.Owner{Kind: lineage.KindRepo, Root: "/r"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(rows, r.Call().SpaceID))
	}
}

func TestOwnerAtReportsAnUnreadableList(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, _, err := setup.NewRows(stubKeys{}, r.Folders).OwnerAt(r.Call().SpaceID, "repo:/r/branch:held"); err == nil {
		t.Fatal("the failure was swallowed")
	}
}

func TestOwnerAtTakesAFailedRowForAPlaceholder(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	path := "/work/never-made"
	failed := spec.State{Phase: spec.PhaseFailed, Detail: "held"}
	r.Seed(spec.Spec{Key: "repo:/r/branch:b", Path: &path, State: failed})
	r.Seed(spec.Spec{Key: "repo:/r/wt:/work/never-made", Path: &path, State: failed})
	rows := setup.NewRows(stubKeys{}, r.Folders)
	cases := []ownerAtCase{
		{name: "a branch row", key: "repo:/r/branch:b", want: lineage.Owner{Kind: lineage.KindPlaceholder, Root: "/r", Path: path, Branch: "b"}},
		{name: "a worktree row", key: "repo:/r/wt:/work/never-made", want: lineage.Owner{Kind: lineage.KindPlaceholder, Root: "/r", Path: path}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(rows, r.Call().SpaceID))
	}
}
