package manager

import (
	"context"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func (m *Manager[S]) ServerForFile(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	srv S,
	err error,
) {
	spec, ok := m.reg.ForFile(filePath)
	if !ok {
		return srv, fmt.Errorf("lsp manager: no server for file: %w", ErrNoServer)
	}
	return m.getOrSpawn(ctx, cwd, worktreePath, spec)
}

func (m *Manager[S]) RunningServerForFile(
	cwd string,
	filePath string,
) (
	srv S,
	err error,
) {
	spec, ok := m.reg.ForFile(filePath)
	if !ok {
		return srv, fmt.Errorf("lsp manager: no server for file: %w", ErrNoServer)
	}
	key := poolKey(cwd, spec.LanguageID)

	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.pool[key]
	if !ok {
		return srv, fmt.Errorf("lsp manager: no running server: %w", ErrNoServer)
	}
	return e.srv, nil
}

func (m *Manager[S]) Status(
	cwd string,
	filePath string,
) (status domlsp.ServerStatus) {
	spec, ok := m.reg.ForFile(filePath)
	if !ok {
		return domlsp.ServerStatus{State: domlsp.ServerUnsupported}
	}
	status = domlsp.ServerStatus{LanguageID: spec.LanguageID, Command: spec.Command}

	m.mu.Lock()
	_, running := m.pool[poolKey(cwd, spec.LanguageID)]
	m.mu.Unlock()

	switch {
	case running:
		status.State = domlsp.ServerRunning
	case !m.installed(spec.Command):
		status.State = domlsp.ServerNotInstalled
	default:
		status.State = domlsp.ServerStopped
	}
	return status
}

func (m *Manager[S]) installed(
	command string,
) bool {
	_, err := m.lookPath(command)
	return err == nil
}
