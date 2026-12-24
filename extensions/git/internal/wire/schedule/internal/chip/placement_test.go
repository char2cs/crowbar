package chip_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type placementCase struct {
	name string
	key  func(r *rig) string
	want int
}

func (tc placementCase) run(t *testing.T) {
	r := newRig(t)
	key := tc.key(r)
	r.seedThread(r.repoKey())
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	requireEqual(t, len(r.chips()), tc.want)
}

func TestPlacementShowsChipsOnlyForOwnedFoldersWithAPath(t *testing.T) {
	cases := []placementCase{
		{"owned with a path", func(r *rig) string { return r.repoKey() }, 1},
		{"a branch row with a path", func(r *rig) string {
			key := owner.BranchKey(r.repo.Dir(), "held")
			r.seed(key, "", r.repo.Dir(), "")
			return key
		}, 1},
		{"unknown key", func(r *rig) string { return "user:none" }, 0},
		{"user folder", func(r *rig) string {
			r.seed("user:1", "", "/u1", "")
			return "user:1"
		}, 0},
		{"owned without a path", func(r *rig) string {
			key := owner.WorktreeKey(r.repo.Dir(), "/unplaced")
			r.seed(key, "", "", "")
			return key
		}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
