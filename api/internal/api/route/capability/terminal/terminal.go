package terminal

import (
	"github.com/gin-gonic/gin"

	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

const (
	idParam      = "id"
	sessionsPath = "/terminals"
	sessionPath  = "/terminals/:sessionId"
	socketPath   = "/terminals/:sessionId/ws"
	themePath    = "/theme"
	profilesPath = "/profiles"
	profilePath  = "/profiles/:id"
)

func Register(
	threads *gin.RouterGroup,
	spaces *gin.RouterGroup,
	host *gin.RouterGroup,
	launcher terminalaccess.Launcher,
	roster terminalaccess.Roster,
	reaper terminalaccess.Reaper,
	attachment terminalaccess.Attachment,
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
	mountScope(threads, threadScope(launcher, roster), reaper, attachment)
	mountScope(spaces, spaceScope(launcher, roster), reaper, attachment)
}

func mountScope(
	rg *gin.RouterGroup,
	s scope,
	reaper terminalaccess.Reaper,
	attachment terminalaccess.Attachment,
) {
	rg.GET(sessionsPath, listSessions(s))
	rg.POST(sessionsPath, createSession(s))
	rg.DELETE(sessionPath, killSession(reaper))
	rg.GET(socketPath, attachSession(attachment))
}

func paramID(c *gin.Context) string {
	return c.Param(idParam)
}
