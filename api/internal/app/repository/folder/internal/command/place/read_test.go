package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestPlacementsOf(t *testing.T) {
	tree := WithThread(t, Fixture(t, TestSpace), "t-b", folder.Placement{Folder: "u-b"})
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
			assert.Equal(t, tc.want, place.ByThread(tree, tc.ids))
		})
	}
}
