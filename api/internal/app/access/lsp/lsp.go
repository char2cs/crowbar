package lsp

import (
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
)

func New(
	assisting assistance.Engine,
	navigating navigation.Engine,
	serving server.Engine,
	tracked tracking.Engine,
	threads Threads,
) Access {
	lookup := cwd{threads: threads}.of
	assistant, actions := assistance.New(assisting, lookup)
	navigator, outline := navigation.New(navigating, lookup)
	commander, lifecycle := server.New(serving, lookup)
	opener, observer := tracking.New(tracked, lookup)
	return Access{
		Assistant: assistant,
		Actions:   actions,
		Navigator: navigator,
		Outline:   outline,
		Commander: commander,
		Lifecycle: lifecycle,
		Opener:    opener,
		Observer:  observer,
	}
}
