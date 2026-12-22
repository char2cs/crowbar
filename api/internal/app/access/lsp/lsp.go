package lsp

import (
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
)

type engine interface {
	assistance.Engine
	navigation.Engine
	server.Engine
	tracking.Engine
}

func New(
	servers engine,
	threads Threads,
) Access {
	lookup := cwd{threads: threads}.of
	assisting := assistance.New(servers, lookup)
	navigating := navigation.New(servers, lookup)
	serving := server.New(servers, lookup)
	tracked := tracking.New(servers, lookup)
	return Access{
		Assistant: assisting,
		Actions:   assisting,
		Navigator: navigating,
		Outline:   navigating,
		Commander: serving,
		Lifecycle: serving,
		Opener:    tracked,
		Observer:  tracked,
	}
}
