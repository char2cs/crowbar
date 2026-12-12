package lsp

import (
	"context"
	"errors"
	"fmt"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server"
)

const (
	restartTimeout        = 30 * time.Second
	DefaultRequestTimeout = 10 * time.Second
)

func New(
	emitter Emitter,
	overrides map[string]registry.ServerSpec,
) Engine {
	reg := registry.New(overrides)
	return newHost(emitter, reg, manager.New(reg, spawnProcess))
}

func spawnProcess(
	ctx context.Context,
	spec registry.ServerSpec,
	worktreePath string,
) (
	srv *server.Session,
	err error,
) {
	srv, err = server.New(ctx, spec.Command, spec.Args, worktreePath, spec.InitializationOptions)
	if err != nil {
		return nil, fmt.Errorf("lsp: spawn %s: %w", spec.Command, err)
	}
	return srv, nil
}

func (e *host[S]) Diagnostics(
	cwd string,
) []domlsp.Diagnostic {
	return e.DiagnosticsSnapshot(cwd)
}

func (e *host[S]) DiagnosticsSnapshot(
	cwd string,
) []domlsp.Diagnostic {
	return e.diag.DiagnosticsSnapshot(cwd)
}

func (e *host[S]) Status(
	cwd string,
	filePath string,
) domlsp.ServerStatus {
	return e.mgr.Status(cwd, filePath)
}

func (e *host[S]) Restart(
	ctx context.Context,
	cwd string,
	filePath string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	srv, err := e.mgr.RunningServerForFile(cwd, filePath)
	if errors.Is(err, manager.ErrNoServer) {
		return e.mgr.Status(cwd, filePath), nil
	}
	if err != nil {
		return e.mgr.Status(cwd, filePath), fmt.Errorf("lsp: restart: %w", err)
	}
	restartCtx, cancel := context.WithTimeout(ctx, restartTimeout)
	defer cancel()
	if err := srv.Replay(restartCtx); err != nil {
		return e.mgr.Status(cwd, filePath), fmt.Errorf("lsp: restart: %w", err)
	}
	return e.mgr.Status(cwd, filePath), nil
}
