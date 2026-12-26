package lsp

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/command"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/navigation"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/session"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	lspnavigation "github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
)

func Register(
	rg *gin.RouterGroup,
	assistant assistance.Assistant,
	navigator lspnavigation.Navigator,
	actions assistance.Actions,
	outline lspnavigation.Outline,
	commander server.Commander,
	opener tracking.Opener,
	observer tracking.Observer,
	lifecycle server.Lifecycle,
) {
	navigation.MountAssistant(rg, assistant)
	navigation.MountNavigator(rg, navigator)
	mountActions(rg, actions)
	mountOutline(rg, outline)
	command.MountCommander(rg, commander)
	session.MountOpener(rg, opener)
	session.MountObserver(rg, observer)
	session.MountLifecycle(rg, lifecycle)
}
