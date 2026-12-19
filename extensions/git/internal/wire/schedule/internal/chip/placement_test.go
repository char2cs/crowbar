package chip_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

type placementCase struct {
	name string
	key  func(r *rig.Rig) string
	want int
}

func (tc placementCase) run(t *testing.T) {
	r := rig.New(t)
	key := tc.key(r)
	r.Thread(r.RepoKey())
	if err := r.Deps().Chips.Set(rig.SpaceID, key, []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	rig.RequireEqual(t, len(r.Chips()), tc.want)
}

func TestPlacementShowsChipsOnlyForOwnedFoldersWithAPath(t *testing.T) {
	cases := []placementCase{
		{"owned with a path", func(r *rig.Rig) string { return r.RepoKey() }, 1},
		{"unknown key", func(r *rig.Rig) string { return "user:none" }, 0},
		{"user folder", func(r *rig.Rig) string {
			r.Seed("user:1", "", "/u1", "")
			return "user:1"
		}, 0},
		{"owned without a path", func(r *rig.Rig) string {
			key := owner.WorktreeKey(r.Repo.Dir(), "/unplaced")
			r.Seed(key, "", "", "")
			return key
		}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
