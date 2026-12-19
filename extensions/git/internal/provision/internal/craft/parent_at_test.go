package craft_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestParentAt(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	builder := craft.New(r.Git, nil, nil)
	parent, err := builder.ParentAt(r.Repo.Dir())
	if err != nil {
		t.Fatalf("parent at: %v", err)
	}
	want := lineage.Parent{Branch: rig.MainBranch, Worktree: r.Repo.Dir()}
	if parent != want {
		t.Fatalf("parent = %+v, want %+v", parent, want)
	}
}
