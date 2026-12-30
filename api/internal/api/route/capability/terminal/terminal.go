package terminal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/terminal/internal/profile"
	terminalattachment "github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	terminallauncher "github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	terminalprofile "github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	terminalreaper "github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	terminalroster "github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	terminaltheme "github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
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
	rows *gin.RouterGroup,
	host *gin.RouterGroup,
	launcher terminallauncher.Launcher,
	roster terminalroster.Roster,
	reaper terminalreaper.Reaper,
	attachment terminalattachment.Attachment,
	theme terminaltheme.Theme,
	profiles terminalprofile.Lister,
	editor terminalprofile.Editor,
) {
	profile.Register(host, theme, profiles, editor)
	mountScope(threads, threadScope(launcher, roster), reaper, attachment)
	mountScope(spaces, spaceScope(launcher, roster), reaper, attachment)
	mountScope(rows, rowScope(launcher, roster), reaper, attachment)
}

func mountScope(
	rg *gin.RouterGroup,
	s scope,
	reaper terminalreaper.Reaper,
	attachment terminalattachment.Attachment,
) {
	rg.GET(sessionsPath, listSessions(s))
	rg.POST(sessionsPath, createSession(s))
	rg.DELETE(sessionPath, killSession(reaper))
	rg.GET(socketPath, attachSession(attachment))
}

func paramID(c *gin.Context) string {
	return c.Param(idParam)
}
