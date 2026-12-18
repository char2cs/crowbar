package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/outbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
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
	launch.Server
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
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodCompletion, params)
}

func (r *requests[S]) Hover(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodHover, params)
}

func (r *requests[S]) Definition(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos domlsp.Position,
) (
	locs []domlsp.Location,
	err error,
) {
	params := outbound.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodDefinition, params)
}

func (r *requests[S]) References(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos domlsp.Position,
) (
	locs []domlsp.Location,
	err error,
) {
	params := outbound.ReferenceParams(absFilePath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodReferences, params)
}

func (r *requests[S]) Rename(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos domlsp.Position,
	newName string,
) (
	edit domlsp.WorkspaceEdit,
	err error,
) {
	params := outbound.RenameParams(absFilePath(worktreePath, filePath), pos, newName)
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, methodRename, params)
	if err != nil || !ok {
		return domlsp.WorkspaceEdit{}, err
	}
	edit, err = client.WorkspaceEditFromResult(raw)
	if err != nil {
		return domlsp.WorkspaceEdit{}, err
	}
	return relWorkspaceEdit(worktreePath, edit), nil
}

func (r *requests[S]) SignatureHelp(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(absFilePath(worktreePath, filePath), pos)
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
	params := outbound.FormattingParams(absFilePath(worktreePath, filePath), options)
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
	params := outbound.DocumentSymbolParams(absFilePath(worktreePath, filePath))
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
	locs []domlsp.Location,
	err error,
) {
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, method, params)
	if err != nil || !ok {
		return nil, err
	}
	locs, err = client.LocationsFromResult(raw)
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
	locations []domlsp.Location,
) []domlsp.Location {
	for i := range locations {
		locations[i].FilePath = fileuri.WorkspaceRelPath(worktreePath, locations[i].FilePath)
	}
	return locations
}

func relWorkspaceEdit(
	worktreePath string,
	edit domlsp.WorkspaceEdit,
) domlsp.WorkspaceEdit {
	if len(edit.Changes) == 0 {
		return edit
	}
	changes := make(map[string][]domlsp.TextEdit, len(edit.Changes))
	for path, edits := range edit.Changes {
		changes[fileuri.WorkspaceRelPath(worktreePath, path)] = edits
	}
	return domlsp.WorkspaceEdit{Changes: changes}
}
