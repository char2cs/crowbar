package host

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
)

type Host[S interface {
	launch.Server
	messenger
	executor
	restorer
}] struct {
	*request.Forwarder[S]
	*request.Sync[S]
	*request.Tokens[S]
	*request.Command[S]
	diag *diagnostic.Store
	mgr  *pool.Servers[S]
}

func New[S interface {
	launch.Server
	messenger
	executor
	restorer
}](
	emitter diagnostic.Emitter,
	reg registry.Registry,
	mgr *pool.Servers[S],
) *Host[S] {
	served := request.New(reg, mgr, request.DefaultTimeout)
	docs := request.NewSync(served)
	diag := diagnostic.New()
	diag.OnDiagnostics(diagnostic.NewPublisher(emitter).Publish)
	mgr.OnDiagnostics(diag.Record)
	mgr.OnReleaseEmpty(func(cwd string) {
		diag.Evict(cwd)
		docs.Evict(cwd)
	})
	return &Host[S]{
		Forwarder: served,
		Sync:      docs,
		Tokens:    request.NewTokens(served),
		Command:   request.NewCommand(served),
		diag:      diag,
		mgr:       mgr,
	}
}
