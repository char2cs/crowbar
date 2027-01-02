package spaceview

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type View struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Root        string `json:"root"`
	Order       int    `json:"order"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	AvatarEmoji string `json:"avatarEmoji,omitempty"`
	Theme       string `json:"theme,omitempty"`
}

func ViewOf(
	source space.Space,
) View {
	return View{
		ID:          source.ID,
		Name:        source.Name,
		Root:        source.Root,
		Order:       source.Order,
		AvatarURL:   avatarURL(source),
		AvatarEmoji: source.Icon.Emoji,
		Theme:       source.Theme,
	}
}

func ViewsOf(
	sources []space.Space,
) (
	views []View,
) {
	views = make([]View, 0, len(sources))
	for _, source := range sources {
		views = append(views, ViewOf(source))
	}
	slices.SortFunc(views, compareViews)
	return views
}

func avatarURL(
	source space.Space,
) string {
	if !source.Icon.HasImage {
		return ""
	}
	return "/v1/spaces/" + source.ID + "/icon?v=" + strconv.FormatInt(source.Icon.ImageVersion, 10)
}

func compareViews(
	a View,
	b View,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}
