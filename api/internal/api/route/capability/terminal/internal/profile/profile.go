package profile

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	terminaltheme "github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
)

const (
	idParam      = "id"
	themePath    = "/theme"
	profilesPath = "/profiles"
	profilePath  = "/profiles/:id"
)

func Register(
	host *gin.RouterGroup,
	theme terminaltheme.Theme,
	profiles profile.Profiles,
	editor profile.Editor,
) {
	host.GET(themePath, getTheme(theme))
	host.PUT(themePath, setTheme(theme))
	host.GET(profilesPath, listProfiles(profiles))
	host.POST(profilesPath, createProfile(editor))
	host.GET(profilePath, getProfile(profiles))
	host.PUT(profilePath, updateProfile(profiles, editor))
	host.DELETE(profilePath, deleteProfile(profiles, editor))
}

func paramID(c *gin.Context) string {
	return c.Param(idParam)
}
