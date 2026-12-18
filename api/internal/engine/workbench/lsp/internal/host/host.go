package host

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/token"
)

type Host[S interface {
	launch.Server
	messenger
	executor
	restorer
}] struct {
	*request.Forwarder[S]
	*document.Sync[S]
	*token.Tokens[S]
	*command.Command[S]
	diag *diagnostic.Store
	mgr  *manager.Manager[S]
}

func New[S interface {
	launch.Server
	messenger
	executor
	restorer
}](
	emitter diagnostic.Emitter,
	reg registry.Registry,
	mgr *manager.Manager[S],
) *Host[S] {
	served := request.New(reg, mgr, request.DefaultTimeout)
	docs := document.New(served)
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
		Tokens:    token.New(served),
		Command:   command.New(served),
		diag:      diag,
		mgr:       mgr,
	}
}
