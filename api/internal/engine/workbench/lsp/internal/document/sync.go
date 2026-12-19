package document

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
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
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
	served   *request.Forwarder[S]
	mu       sync.Mutex
	versions map[string]int
}

func New[S interface {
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
	served *request.Forwarder[S],
) *Sync[S] {
	return &Sync[S]{served: served, versions: make(map[string]int)}
}

func docKey(
	cwd string,
	uri string,
) string {
	return cwd + docKeySeparator + uri
}

func (d *Sync[S]) openVersion(
	key string,
) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.versions[key] = firstVersion
	return firstVersion
}

func (d *Sync[S]) nextVersion(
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

func (d *Sync[S]) forgetVersion(
	key string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.versions, key)
}

func (d *Sync[S]) Evict(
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

func (d *Sync[S]) DidOpen(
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
			"version":    d.openVersion(docKey(cwd, uri)),
			"text":       text,
		},
	}
	srv, found, err := d.served.Acquire(ctx, cwd, worktreePath, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidOpen, err)
	}
	if !found {
		return nil
	}
	return d.send(ctx, srv, methodDidOpen, params)
}

func (d *Sync[S]) DidChange(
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
			"version": d.nextVersion(docKey(cwd, uri)),
		},
		"contentChanges": []any{map[string]any{"text": text}},
	}
	_, err := d.served.Serve(ctx, cwd, worktreePath, filePath, func(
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

func (d *Sync[S]) DidClose(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) error {
	uri := fileuri.URIFromPath(fileuri.AbsPath(worktreePath, filePath))
	params := map[string]any{
		"textDocument": map[string]any{"uri": uri},
	}
	d.forgetVersion(docKey(cwd, uri))
	srv, found, err := d.served.Running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidClose, err)
	}
	if !found {
		return nil
	}
	defer d.served.ReleaseFile(ctx, cwd, filePath)
	return d.send(ctx, srv, methodDidClose, params)
}

func (d *Sync[S]) DidSave(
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
	srv, found, err := d.served.Running(cwd, filePath)
	if err != nil {
		return fmt.Errorf("lsp: %s: %w", methodDidSave, err)
	}
	if !found {
		return nil
	}
	return d.send(ctx, srv, methodDidSave, params)
}

func (d *Sync[S]) send(
	ctx context.Context,
	srv S,
	method string,
	params any,
) error {
	notifyCtx, cancel := context.WithTimeout(ctx, d.served.Timeout())
	defer cancel()
	if err := srv.Notify(notifyCtx, method, params); err != nil {
		return fmt.Errorf("lsp: %s: %w", method, err)
	}
	return nil
}
