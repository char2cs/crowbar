package rig_test

import (
	"slices"
	"testing"

	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

func TestRigSeedsTheRepoFolderAndExposesItsBranches(t *testing.T) {
	r := rig.New(t)
	key, path := r.Branch(rig.FeatBranch, r.RepoKey())
	rig.RequireEqual(t, key, owner.WorktreeKey(r.Repo.Dir(), path))
	listed, err := r.Deps().Folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	keys := []string{}
	for _, entry := range listed {
		keys = append(keys, entry.Key)
	}
	slices.Sort(keys)
	want := []string{r.RepoKey(), key}
	slices.Sort(want)
	if !slices.Equal(keys, want) {
		t.Fatalf("folders = %v, want %v", keys, want)
	}
}

func TestRigServiceRunsOnTheWiredDeps(t *testing.T) {
	r := rig.New(t)
	r.Thread(r.RepoKey())
	if err := r.Service().Timer(rig.SpaceID, "nope"); err == nil {
		t.Fatal("an unknown timer succeeded")
	}
	rig.RequireEqual(t, r.ReviewIcon(), "")
	rig.RequireEqual(t, len(r.Chips()), 0)
	var _ port.Deps = r.Deps()
}
