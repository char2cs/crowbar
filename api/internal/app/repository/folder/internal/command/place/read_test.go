package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPlacementsOf(t *testing.T) {
	tree := spy.WithThread(t, spy.Fixture(t, spy.TestSpace), "t-b", folder.Placement{Folder: "u-b"})
	cases := []struct {
		name string
		ids  []domain.ThreadID
		want map[domain.ThreadID]folder.Placement
	}{
		{"both placed", []domain.ThreadID{"t-a", "t-b"}, map[domain.ThreadID]folder.Placement{
			"t-a": {Folder: "u-a", Order: 2},
			"t-b": {Folder: "u-b"},
		}},
		{"unknown skipped", []domain.ThreadID{"t-a", "nowhere"}, map[domain.ThreadID]folder.Placement{"t-a": {Folder: "u-a", Order: 2}}},
		{"no ids", nil, map[domain.ThreadID]folder.Placement{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, place.PlacementsOf(tree, tc.ids))
		})
	}
}

func TestNearestOwnedFolder(t *testing.T) {
	tree := spy.Fixture(t, spy.TestSpace)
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
			got, found := place.NearestOwnedFolder(tree, tc.from)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}
