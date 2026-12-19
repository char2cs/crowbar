package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/list"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/post"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/reply"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/resolve"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/wait"
)

type Service struct {
	deps     port.Deps
	poster   *post.Poster
	replier  *reply.Replier
	resolver *resolve.Resolver
	lister   *list.Lister
	waiter   *wait.Waiter
	scoper   *scope.Scoper
}

func New(deps port.Deps) *Service {
	return &Service{
		deps:     deps,
		poster:   post.New(deps),
		replier:  reply.New(deps),
		resolver: resolve.New(deps),
		lister:   list.New(deps),
		waiter:   wait.New(deps),
		scoper:   scope.New(deps),
	}
}

func (s *Service) Tools() map[string]route.ToolFunc {
	return map[string]route.ToolFunc{
		invoke.NameBranchOut:    s.deps.BranchOut.BranchOut,
		invoke.NameSetBranch:    s.deps.Rename.SetBranchName,
		invoke.NamePost:         s.poster.Handle,
		invoke.NameReply:        s.replier.Handle,
		invoke.NameResolve:      s.resolver.Handle,
		invoke.NameList:         s.lister.Handle,
		invoke.NameScope:        s.scoper.Tool,
		invoke.NameWaitComments: s.waiter.Handle,
	}
}

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{invoke.ActionScope: s.scoper.Action}
}
