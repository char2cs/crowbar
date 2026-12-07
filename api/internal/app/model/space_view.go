package model

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type SpaceView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Root        string `json:"root"`
	Order       int    `json:"order"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	AvatarEmoji string `json:"avatarEmoji,omitempty"`
}

func SpaceViewOf(
	source space.Space,
) SpaceView {
	return SpaceView{
		ID:          source.ID,
		Name:        source.Name,
		Root:        source.Root,
		Order:       source.Order,
		AvatarURL:   spaceAvatarURL(source),
		AvatarEmoji: source.Icon.Emoji,
	}
}

func SpaceViewsOf(
	sources []space.Space,
) (
	views []SpaceView,
) {
	views = make([]SpaceView, 0, len(sources))
	for _, source := range sources {
		views = append(views, SpaceViewOf(source))
	}
	slices.SortFunc(views, compareSpaceViews)
	return views
}

func spaceAvatarURL(
	source space.Space,
) string {
	if !source.Icon.HasImage {
		return ""
	}
	return "/v1/spaces/" + source.ID + "/icon?v=" + strconv.FormatInt(source.Icon.ImageVersion, 10)
}

func compareSpaceViews(
	a SpaceView,
	b SpaceView,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}
