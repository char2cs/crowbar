package request

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
)

const (
	methodDidOpen   = "textDocument/didOpen"
	methodDidChange = "textDocument/didChange"
	methodDidClose  = "textDocument/didClose"
	methodDidSave   = "textDocument/didSave"

	docKeySeparator = "|"
	firstVersion    = 1
	changedVersion  = 2
)

type Sync[S interface {
	launch.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
	Notify(
		ctx context.Context,
		method string,
		params any,
	) error
}] struct {
	served   *Forwarder[S]
	mu       sync.Mutex
	versions map[string]int
}

func NewSync[S interface {
	launch.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
	Notify(
		ctx context.Context,
		method string,
		params any,
	) error
}](
	served *Forwarder[S],
) *Sync[S] {
	return &Sync[S]{served: served, versions: make(map[string]int)}
}

func docKey(
	cwd string,
	uri string,
) string {
	return cwd + docKeySeparator + uri
}

func (s *Sync[S]) openVersion(
	key string,
) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[key] = firstVersion
	return firstVersion
}

func (s *Sync[S]) nextVersion(
	key string,
) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[key]++
	if s.versions[key] < changedVersion {
		s.versions[key] = changedVersion
	}
	return s.versions[key]
}

func (s *Sync[S]) forgetVersion(
	key string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.versions, key)
}

func (s *Sync[S]) Evict(
	cwd string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := cwd + docKeySeparator
	for key := range s.versions {
		if strings.HasPrefix(key, prefix) {
			delete(s.versions, key)
		}
	}
}

func (s *Sync[S]) DidOpen(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	languageID string,
	text string,
) error {
	abs := fileuri.AbsPath(worktreePath, filePath)
	if rel, err := filepath.Rel(worktreePath, abs); err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("lsp: %s: %w: %q is outside the workspace",
			methodDidOpen, problem.ErrInvalidArgument, filePath)
	}
	uri := fileuri.URIFromPath(abs)
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":        uri,
			"languageId": languageID,
			"version":    s.openVersion(docKey(cwd, uri)),
			"text":       text,
		},
	}
	srv, found, err := s.served.Acquire(ctx, cwd, worktreePath, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidOpen, err)
	}
	if !found {
		return nil
	}
	return s.send(ctx, srv, methodDidOpen, params)
}

func (s *Sync[S]) DidChange(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	text string,
) error {
	uri := fileuri.URIFromPath(fileuri.AbsPath(worktreePath, filePath))
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":     uri,
			"version": s.nextVersion(docKey(cwd, uri)),
		},
		"contentChanges": []any{map[string]any{"text": text}},
	}
	_, err := s.served.Serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) error {
		return srv.Notify(reqCtx, methodDidChange, params)
	})
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidChange, err)
	}
	return nil
}

func (s *Sync[S]) DidClose(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) error {
	uri := fileuri.URIFromPath(fileuri.AbsPath(worktreePath, filePath))
	params := map[string]any{
		"textDocument": map[string]any{"uri": uri},
	}
	s.forgetVersion(docKey(cwd, uri))
	srv, found, err := s.served.Running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidClose, err)
	}
	if !found {
		return nil
	}
	defer s.served.ReleaseFile(ctx, cwd, filePath)
	return s.send(ctx, srv, methodDidClose, params)
}

func (s *Sync[S]) DidSave(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) error {
	params := map[string]any{
		"textDocument": map[string]any{
			"uri": fileuri.URIFromPath(fileuri.AbsPath(worktreePath, filePath)),
		},
	}
	srv, found, err := s.served.Running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidSave, err)
	}
	if !found {
		return nil
	}
	return s.send(ctx, srv, methodDidSave, params)
}

func (s *Sync[S]) send(
	ctx context.Context,
	srv S,
	method string,
	params any,
) error {
	notifyCtx, cancel := context.WithTimeout(ctx, s.served.Timeout())
	defer cancel()
	if err := srv.Notify(notifyCtx, method, params); err != nil {
		return fmt.Errorf("lsp: %s: %w", method, err)
	}
	return nil
}
