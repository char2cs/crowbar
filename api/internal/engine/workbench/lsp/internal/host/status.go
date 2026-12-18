package host

import (
	"context"
	"errors"
	"fmt"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
)

const restartTimeout = 30 * time.Second

func (e *Host[S]) DiagnosticsSnapshot(
	cwd string,
) []domlsp.Diagnostic {
	return e.diag.DiagnosticsSnapshot(cwd)
}

func (e *Host[S]) Status(
	cwd string,
	filePath string,
) domlsp.ServerStatus {
	return e.mgr.Status(cwd, filePath)
}

func (e *Host[S]) Restart(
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
