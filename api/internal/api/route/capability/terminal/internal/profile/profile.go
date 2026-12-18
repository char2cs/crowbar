package profile

import (
	"github.com/gin-gonic/gin"

	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

const (
	idParam      = "id"
	themePath    = "/theme"
	profilesPath = "/profiles"
	profilePath  = "/profiles/:id"
)

func Register(
	host *gin.RouterGroup,
	theme terminalaccess.Theme,
	profiles terminalaccess.Profiles,
	editor terminalaccess.ProfileEditor,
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
