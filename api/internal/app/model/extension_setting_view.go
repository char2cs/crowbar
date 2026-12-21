package model

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
)

func ExtensionSettingViewsOf(
	entries []reading.ExtensionEntry,
) (
	views []SettingView,
) {
	views = make([]SettingView, 0, len(entries))
	for _, entry := range entries {
		view := SettingViewOf(entry.Value)
		view.Extension = entry.Extension.String()
		view.Section = entry.Setting.Section
		view.Title = entry.Setting.Title
		view.Description = entry.Setting.Description
		view.Type = entry.Setting.Type
		view.Default = entry.Setting.Default
		view.Scope = entry.Setting.Scope
		views = append(views, view)
	}
	return views
}
