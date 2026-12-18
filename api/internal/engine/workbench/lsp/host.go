package lsp

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

type host[S interface {
	launch.Server
	messenger
	executor
	restorer
}] struct {
	*requests[S]
	*documentSync[S]
	*semanticTokens[S]
	*executeCommand[S]
	diag *diagnostics
	mgr  *manager.Manager[S]
}

func newHost[S interface {
	launch.Server
	messenger
	executor
	restorer
}](
	emitter Emitter,
	reg registry.Registry,
	mgr *manager.Manager[S],
) *host[S] {
	served := &requests[S]{reg: reg, mgr: mgr, timeout: DefaultRequestTimeout}
	docs := &documentSync[S]{served: served, versions: make(map[string]int)}
	diag := newDiagnostics()
	diag.OnDiagnostics((&publisher{emitter: emitter}).publish)
	mgr.OnDiagnostics(diag.record)
	mgr.OnReleaseEmpty(func(cwd string) {
		diag.evict(cwd)
		docs.evict(cwd)
	})
	return &host[S]{
		requests:       served,
		documentSync:   docs,
		semanticTokens: &semanticTokens[S]{served: served},
		executeCommand: &executeCommand[S]{served: served},
		diag:           diag,
		mgr:            mgr,
	}
}
