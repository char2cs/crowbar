package terminal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/terminal/internal/profile"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

const (
	idParam      = "id"
	sessionsPath = "/terminals"
	sessionPath  = "/terminals/:sessionId"
	socketPath   = "/terminals/:sessionId/ws"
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
	profile.Register(host, theme, profiles, editor)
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
