package spaceview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestSpaceViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source space.Space
		want   spaceview.View
	}{
		{
			"plain space",
			space.Space{ID: "s1", Name: "Work", Root: "/src", Order: 2},
			spaceview.View{ID: "s1", Name: "Work", Root: "/src", Order: 2},
		},
		{
			"emoji icon",
			space.Space{ID: "s1", Icon: space.Icon{Emoji: "x"}},
			spaceview.View{ID: "s1", AvatarEmoji: "x"},
		},
		{
			"a theme, as it was given",
			space.Space{ID: "s1", Theme: `{"opacity":1}`},
			spaceview.View{ID: "s1", Theme: `{"opacity":1}`},
		},
		{
			"image icon is versioned",
			space.Space{ID: "s1", Icon: space.Icon{HasImage: true, ImageVersion: 7}},
			spaceview.View{ID: "s1", AvatarURL: "/v1/spaces/s1/icon?v=7"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, spaceview.ViewOf(tc.source))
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
			assert.Equal(t, tc.wantIDs, spaceViewIDs(spaceview.ViewsOf(tc.sources)))
		})
	}
}

func spaceViewIDs(
	views []spaceview.View,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
