package lsp

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/command"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/navigation"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/session"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

func Register(
	rg *gin.RouterGroup,
	assistant lspaccess.Assistant,
	navigator lspaccess.Navigator,
	actions lspaccess.Actions,
	outline lspaccess.Outline,
	commander lspaccess.Commander,
	opener lspaccess.Opener,
	observer lspaccess.Observer,
	lifecycle lspaccess.Lifecycle,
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
