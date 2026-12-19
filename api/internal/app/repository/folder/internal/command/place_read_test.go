package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPlacementsOf(t *testing.T) {
	tree := withThread(t, fixture(t, testSpace), "t-b", folder.Placement{Folder: "u-b"})
	cases := []struct {
		name string
		ids  []thread.ID
		want map[thread.ID]folder.Placement
	}{
		{"both placed", []thread.ID{"t-a", "t-b"}, map[thread.ID]folder.Placement{
			"t-a": {Folder: "u-a", Order: 2},
			"t-b": {Folder: "u-b"},
		}},
		{"unknown skipped", []thread.ID{"t-a", "nowhere"}, map[thread.ID]folder.Placement{"t-a": {Folder: "u-a", Order: 2}}},
		{"no ids", nil, map[thread.ID]folder.Placement{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, command.PlacementsOf(tree, tc.ids))
		})
	}
}

func TestNearestOwnedFolder(t *testing.T) {
	tree := fixture(t, testSpace)
	cases := []struct {
		name  string
		from  string
		want  string
		found bool
	}{
		{"owned folder itself", "repo", "repo", true},
		{"user folder inside an owned one", "u-in", "repo", true},
		{"user folder outside any owned one", "u-deep", "", false},
		{"space level", "", "", false},
		{"unknown folder", "nowhere", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := command.NearestOwnedFolder(tree, tc.from)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}
