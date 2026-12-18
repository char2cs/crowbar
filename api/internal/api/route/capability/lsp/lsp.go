package lsp

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/command"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/navigate"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/session"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/structure"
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
	navigate.MountAssistant(rg, assistant)
	navigate.MountNavigator(rg, navigator)
	structure.MountActions(rg, actions)
	structure.MountOutline(rg, outline)
	command.MountCommander(rg, commander)
	session.MountOpener(rg, opener)
	session.MountObserver(rg, observer)
	session.MountLifecycle(rg, lifecycle)
}
