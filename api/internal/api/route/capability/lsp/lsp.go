package lsp

import (
	"github.com/gin-gonic/gin"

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
	mountAssistant(rg, assistant)
	mountNavigator(rg, navigator)
	mountActions(rg, actions)
	mountOutline(rg, outline)
	mountCommander(rg, commander)
	mountOpener(rg, opener)
	mountObserver(rg, observer)
	mountLifecycle(rg, lifecycle)
}
