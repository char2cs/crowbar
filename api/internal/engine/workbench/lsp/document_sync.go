package lsp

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

type documentSync[S interface {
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
	served   *requests[S]
	mu       sync.Mutex
	versions map[string]int
}

func docKey(
	cwd string,
	uri string,
) string {
	return cwd + docKeySeparator + uri
}

func (d *documentSync[S]) openVersion(
	key string,
) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.versions[key] = firstVersion
	return firstVersion
}

func (d *documentSync[S]) nextVersion(
	key string,
) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.versions[key]++
	if d.versions[key] < changedVersion {
		d.versions[key] = changedVersion
	}
	return d.versions[key]
}

func (d *documentSync[S]) forgetVersion(
	key string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.versions, key)
}

func (d *documentSync[S]) evict(
	cwd string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	prefix := cwd + docKeySeparator
	for key := range d.versions {
		if strings.HasPrefix(key, prefix) {
			delete(d.versions, key)
		}
	}
}

func (d *documentSync[S]) DidOpen(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	languageID string,
	text string,
) error {
	abs := absFilePath(worktreePath, filePath)
	if rel, err := filepath.Rel(worktreePath, abs); err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("lsp: %s: %w: %q is outside the workspace",
			methodDidOpen, problem.ErrInvalidArgument, filePath)
	}
	uri := fileuri.URIFromPath(abs)
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":        uri,
			"languageId": languageID,
			"version":    d.openVersion(docKey(cwd, uri)),
			"text":       text,
		},
	}
	srv, found, err := d.served.acquire(ctx, cwd, worktreePath, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidOpen, err)
	}
	if !found {
		return nil
	}
	return d.send(ctx, srv, methodDidOpen, params)
}

func (d *documentSync[S]) DidChange(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	text string,
) error {
	uri := fileuri.URIFromPath(absFilePath(worktreePath, filePath))
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":     uri,
			"version": d.nextVersion(docKey(cwd, uri)),
		},
		"contentChanges": []any{map[string]any{"text": text}},
	}
	_, err := d.served.serve(ctx, cwd, worktreePath, filePath, func(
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

func (d *documentSync[S]) DidClose(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) error {
	uri := fileuri.URIFromPath(absFilePath(worktreePath, filePath))
	params := map[string]any{
		"textDocument": map[string]any{"uri": uri},
	}
	d.forgetVersion(docKey(cwd, uri))
	srv, found, err := d.served.running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidClose, err)
	}
	if !found {
		return nil
	}
	defer d.served.releaseFile(ctx, cwd, filePath)
	return d.send(ctx, srv, methodDidClose, params)
}

func (d *documentSync[S]) DidSave(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) error {
	params := map[string]any{
		"textDocument": map[string]any{
			"uri": fileuri.URIFromPath(absFilePath(worktreePath, filePath)),
		},
	}
	srv, found, err := d.served.running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidSave, err)
	}
	if !found {
		return nil
	}
	return d.send(ctx, srv, methodDidSave, params)
}

func (d *documentSync[S]) send(
	ctx context.Context,
	srv S,
	method string,
	params any,
) error {
	notifyCtx, cancel := context.WithTimeout(ctx, d.served.timeout)
	defer cancel()
	if err := srv.Notify(notifyCtx, method, params); err != nil {
		return fmt.Errorf("lsp: %s: %w", method, err)
	}
	return nil
}
