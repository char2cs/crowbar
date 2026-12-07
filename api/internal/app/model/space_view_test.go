package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestSpaceViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source space.Space
		want   model.SpaceView
	}{
		{
			"plain space",
			space.Space{ID: "s1", Name: "Work", Root: "/src", Order: 2},
			model.SpaceView{ID: "s1", Name: "Work", Root: "/src", Order: 2},
		},
		{
			"emoji icon",
			space.Space{ID: "s1", Icon: space.Icon{Emoji: "x"}},
			model.SpaceView{ID: "s1", AvatarEmoji: "x"},
		},
		{
			"image icon is versioned",
			space.Space{ID: "s1", Icon: space.Icon{HasImage: true, ImageVersion: 7}},
			model.SpaceView{ID: "s1", AvatarURL: "/v1/spaces/s1/icon?v=7"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.SpaceViewOf(tc.source))
		})
	}
}

func TestSpaceViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		sources []space.Space
		wantIDs []string
	}{
		{"empty", nil, []string{}},
		{
			"sorted by order then id",
			[]space.Space{{ID: "c", Order: 1}, {ID: "b", Order: 1}, {ID: "a", Order: 2}},
			[]string{"b", "c", "a"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantIDs, spaceViewIDs(model.SpaceViewsOf(tc.sources)))
		})
	}
}

func spaceViewIDs(
	views []model.SpaceView,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
