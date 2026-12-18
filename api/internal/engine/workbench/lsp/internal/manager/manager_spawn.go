package manager

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func (m *Manager[S]) getOrSpawn(
	ctx context.Context,
	cwd string,
	worktreePath string,
	spec registry.ServerSpec,
) (
	srv S,
	err error,
) {
	key := poolKey(cwd, spec.LanguageID)
	if running, found := m.retain(key); found {
		return running, nil
	}
	if _, err := m.lookPath(spec.Command); err != nil {
		return srv, fmt.Errorf("lsp manager: %s not installed: %w", spec.Command, ErrNoServer)
	}

	spawned, err := m.spawnAndWire(ctx, cwd, spec, worktreePath)
	if err != nil {
		return srv, err
	}
	winner, won := m.claim(key, spawned)
	if !won {
		closeServer(spawned)
	}
	return winner, nil
}

func (m *Manager[S]) retain(
	key string,
) (
	srv S,
	found bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.pool[key]
	if !ok {
		return srv, false
	}
	e.refs++
	return e.srv, true
}

func (m *Manager[S]) claim(
	key string,
	srv S,
) (
	winner S,
	won bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.pool[key]; ok {
		existing.refs++
		return existing.srv, false
	}
	m.pool[key] = &entry[S]{srv: srv, refs: 1}
	return srv, true
}

func (m *Manager[S]) spawnAndWire(
	ctx context.Context,
	cwd string,
	spec registry.ServerSpec,
	worktreePath string,
) (
	srv S,
	err error,
) {
	srv, err = m.spawn(ctx, spec, worktreePath)
	if errors.Is(err, exec.ErrNotFound) {
		return srv, fmt.Errorf("lsp manager: %s not installed: %w", spec.Command, ErrNoServer)
	}
	if err != nil {
		return srv, fmt.Errorf("lsp manager: spawn %s: %w", spec.Command, err)
	}

	m.mu.Lock()
	cb := m.onDiag
	m.mu.Unlock()

	if cb != nil {
		srv.OnDiagnostics(stampCwd(cwd, worktreePath, cb))
	}
	srv.OnExit(func() { m.onServerExit(cwd, spec.LanguageID) })

	initCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), initializeTimeout)
	defer cancel()
	if err := srv.Initialize(initCtx, worktreePath); err != nil {
		return srv, errors.Join(fmt.Errorf("lsp manager: initialize %s: %w", spec.Command, err), srv.Close())
	}
	return srv, nil
}

func stampCwd(
	cwd string,
	worktreePath string,
	cb func(domlsp.DiagnosticsEvent),
) func(domlsp.DiagnosticsEvent) {
	return func(
		event domlsp.DiagnosticsEvent,
	) {
		event.WsID = cwd
		event.Diagnostics = relDiagnostics(worktreePath, event.Diagnostics)
		cb(event)
	}
}

func relDiagnostics(
	worktreePath string,
	diagnostics []domlsp.Diagnostic,
) []domlsp.Diagnostic {
	for i := range diagnostics {
		diagnostics[i].FilePath = fileuri.WorkspaceRelPath(worktreePath, diagnostics[i].FilePath)
	}
	return diagnostics
}

func closeServer[S launch.Server](
	srv S,
) {
	if err := srv.Close(); err != nil {
		slog.Warn("lsp manager: close server", "err", err)
	}
}
