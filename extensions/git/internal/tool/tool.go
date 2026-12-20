package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/list"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/post"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/reply"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/resolve"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/wait"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
)

type Tool interface {
	Tools() map[string]route.ToolFunc
	Actions() map[string]route.ActionFunc
}

func New(deps port.Deps) Tool {
	return &service{
		deps:     deps,
		poster:   post.New(deps),
		replier:  reply.New(deps),
		resolver: resolve.New(deps),
		lister:   list.New(deps),
		waiter:   wait.New(deps),
		scoper:   scope.New(deps),
	}
}
