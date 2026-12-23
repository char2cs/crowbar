package settingsview

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

type SettingView struct {
	Key         string `json:"key"`
	Extension   string `json:"extension,omitempty"`
	Section     string `json:"section,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Default     any    `json:"default,omitempty"`
	Scope       string `json:"scope,omitempty"`
	Space       string `json:"space,omitempty"`
	Value       string `json:"value"`
	Reset       bool   `json:"reset,omitempty"`
}

func SettingViewOf(
	source setting.Value,
) SettingView {
	return SettingView{
		Key:   source.Key.String(),
		Space: source.Space,
		Value: source.Raw,
		Reset: source.Reset,
	}
}

func SettingViewsOf(
	sources []setting.Value,
) (
	views []SettingView,
) {
	views = make([]SettingView, 0, len(sources))
	for _, source := range sources {
		views = append(views, SettingViewOf(source))
	}
	slices.SortFunc(views, compareSettingViews)
	return views
}

func compareSettingViews(
	a SettingView,
	b SettingView,
) int {
	return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Space, b.Space))
}
