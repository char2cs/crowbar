package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

const (
	methodCompletion     = "textDocument/completion"
	methodHover          = "textDocument/hover"
	methodDefinition     = "textDocument/definition"
	methodReferences     = "textDocument/references"
	methodRename         = "textDocument/rename"
	methodSignatureHelp  = "textDocument/signatureHelp"
	methodFormatting     = "textDocument/formatting"
	methodDocumentSymbol = "textDocument/documentSymbol"
)

type requests[S interface {
	manager.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
}] struct {
	reg     registry.Registry
	mgr     *manager.Manager[S]
	timeout time.Duration
}

func (r *requests[S]) Completion(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := convert.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodCompletion, params)
}

func (r *requests[S]) Hover(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := convert.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodHover, params)
}

func (r *requests[S]) Definition(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	params := convert.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodDefinition, params)
}

func (r *requests[S]) References(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	params := convert.ReferenceParams(absFilePath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodReferences, params)
}

func (r *requests[S]) Rename(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
	newName string,
) (
	applied edit.WorkspaceEdit,
	err error,
) {
	params := convert.RenameParams(absFilePath(worktreePath, filePath), pos, newName)
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, methodRename, params)
	if err != nil || !ok {
		return edit.WorkspaceEdit{}, err
	}
	applied, err = convert.WorkspaceEditFromResult(raw)
	if err != nil {
		return edit.WorkspaceEdit{}, err
	}
	return relWorkspaceEdit(worktreePath, applied), nil
}

func (r *requests[S]) SignatureHelp(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := convert.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodSignatureHelp, params)
}

func (r *requests[S]) Formatting(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	options domlsp.FormattingOptions,
) (
	raw json.RawMessage,
	err error,
) {
	params := convert.FormattingParams(absFilePath(worktreePath, filePath), options)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodFormatting, params)
}

func (r *requests[S]) DocumentSymbol(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	params := convert.DocumentSymbolParams(absFilePath(worktreePath, filePath))
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodDocumentSymbol, params)
}

func (r *requests[S]) locations(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
) (
	locs []span.Location,
	err error,
) {
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, method, params)
	if err != nil || !ok {
		return nil, err
	}
	locs, err = convert.LocationsFromResult(raw)
	if err != nil {
		return nil, err
	}
	return relLocations(worktreePath, locs), nil
}

func (r *requests[S]) rawRequest(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
) (
	raw json.RawMessage,
	err error,
) {
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, method, params)
	if err != nil || !ok {
		return nil, err
	}
	return raw, nil
}

func (r *requests[S]) request(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
) (
	raw json.RawMessage,
	ok bool,
	err error,
) {
	ok, err = r.serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) (requestErr error) {
		raw, requestErr = srv.Request(reqCtx, method, params)
		return requestErr
	})
	if err != nil {
		return nil, false, fmt.Errorf("lsp: %s: %w", method, err)
	}
	return raw, ok, nil
}

func (r *requests[S]) serve(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	fn func(reqCtx context.Context, srv S) error,
) (
	served bool,
	err error,
) {
	srv, found, err := r.acquire(ctx, cwd, worktreePath, filePath)
	if err != nil || !found {
		return false, err
	}
	defer r.releaseFile(ctx, cwd, filePath)

	reqCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	return true, fn(reqCtx, srv)
}

func (r *requests[S]) acquire(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	srv S,
	found bool,
	err error,
) {
	srv, err = r.mgr.ServerForFile(ctx, cwd, worktreePath, filePath)
	if errors.Is(err, manager.ErrNoServer) {
		return srv, false, nil
	}
	return srv, err == nil, err
}

func (r *requests[S]) running(
	cwd string,
	filePath string,
) (
	srv S,
	found bool,
	err error,
) {
	srv, err = r.mgr.RunningServerForFile(cwd, filePath)
	if errors.Is(err, manager.ErrNoServer) {
		return srv, false, nil
	}
	return srv, err == nil, err
}

func (r *requests[S]) releaseFile(
	ctx context.Context,
	cwd string,
	filePath string,
) {
	spec, ok := r.reg.ForFile(filePath)
	if !ok {
		return
	}
	r.mgr.Release(ctx, cwd, spec.LanguageID)
}

func absFilePath(
	worktreePath string,
	filePath string,
) string {
	if filepath.IsAbs(filePath) {
		return filePath
	}
	return filepath.Join(worktreePath, filePath)
}

func relLocations(
	worktreePath string,
	locations []span.Location,
) []span.Location {
	for i := range locations {
		locations[i].FilePath = convert.WorkspaceRelPath(worktreePath, locations[i].FilePath)
	}
	return locations
}

func relWorkspaceEdit(
	worktreePath string,
	applied edit.WorkspaceEdit,
) edit.WorkspaceEdit {
	if len(applied.Changes) == 0 {
		return applied
	}
	changes := make(map[string][]edit.TextEdit, len(applied.Changes))
	for path, edits := range applied.Changes {
		changes[convert.WorkspaceRelPath(worktreePath, path)] = edits
	}
	return edit.WorkspaceEdit{Changes: changes}
}
