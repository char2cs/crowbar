package pool

import (
	"context"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func (s *Servers[S]) ServerForFile(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	srv S,
	err error,
) {
	spec, ok := s.reg.ForFile(filePath)
	if !ok {
		return srv, fmt.Errorf("lsp manager: no server for file: %w", ErrNoServer)
	}
	return s.getOrSpawn(ctx, cwd, worktreePath, spec)
}

func (s *Servers[S]) RunningServerForFile(
	cwd string,
	filePath string,
) (
	srv S,
	err error,
) {
	spec, ok := s.reg.ForFile(filePath)
	if !ok {
		return srv, fmt.Errorf("lsp manager: no server for file: %w", ErrNoServer)
	}
	key := poolKey(cwd, spec.LanguageID)

	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pool[key]
	if !ok {
		return srv, fmt.Errorf("lsp manager: no running server: %w", ErrNoServer)
	}
	return e.srv, nil
}

func (s *Servers[S]) Status(
	cwd string,
	filePath string,
) (status domlsp.ServerStatus) {
	spec, ok := s.reg.ForFile(filePath)
	if !ok {
		return domlsp.ServerStatus{State: domlsp.ServerUnsupported}
	}
	status = domlsp.ServerStatus{LanguageID: spec.LanguageID, Command: spec.Command}

	s.mu.Lock()
	_, running := s.pool[poolKey(cwd, spec.LanguageID)]
	s.mu.Unlock()

	switch {
	case running:
		status.State = domlsp.ServerRunning
	case !s.installed(spec.Command):
		status.State = domlsp.ServerNotInstalled
	default:
		status.State = domlsp.ServerStopped
	}
	return status
}

func (s *Servers[S]) installed(
	command string,
) bool {
	_, err := s.lookPath(command)
	return err == nil
}
