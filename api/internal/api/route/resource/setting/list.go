package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
)

func list(
	reader reading.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		values, err := reader.ListCore(c.Request.Context(), c.Query(spaceQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		entries, err := reader.ListInstalled(c.Request.Context(), c.Query(spaceQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, append(settingsview.SettingViewsOf(values), extensionSettingViews(entries)...))
	}
}

func extensionSettingViews(
	entries []reading.ExtensionEntry,
) (
	views []settingsview.SettingView,
) {
	views = make([]settingsview.SettingView, 0, len(entries))
	for _, entry := range entries {
		view := settingsview.SettingViewOf(entry.Value)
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
