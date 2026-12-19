package request

import (
	"context"
	"encoding/json"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	domainedit "github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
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

type Forwarder[S interface {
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

const DefaultTimeout = 10 * time.Second

func New[S interface {
	launch.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
}](
	reg registry.Registry,
	mgr *manager.Manager[S],
	timeout time.Duration,
) *Forwarder[S] {
	return &Forwarder[S]{reg: reg, mgr: mgr, timeout: timeout}
}

func (r *Forwarder[S]) Completion(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(fileuri.AbsPath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodCompletion, params)
}

func (r *Forwarder[S]) Hover(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(fileuri.AbsPath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodHover, params)
}

func (r *Forwarder[S]) Definition(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	params := outbound.TextDocumentPositionParams(fileuri.AbsPath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodDefinition, params)
}

func (r *Forwarder[S]) References(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	params := outbound.ReferenceParams(fileuri.AbsPath(worktreePath, filePath), pos)
	return r.locations(ctx, cwd, worktreePath, filePath, methodReferences, params)
}

func (r *Forwarder[S]) Rename(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
	newName string,
) (
	edit domainedit.WorkspaceEdit,
	err error,
) {
	params := outbound.RenameParams(fileuri.AbsPath(worktreePath, filePath), pos, newName)
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, methodRename, params)
	if err != nil || !ok {
		return domainedit.WorkspaceEdit{}, err
	}
	edit, err = client.WorkspaceEditFromResult(raw)
	if err != nil {
		return domainedit.WorkspaceEdit{}, err
	}
	return relWorkspaceEdit(worktreePath, edit), nil
}

func (r *Forwarder[S]) SignatureHelp(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.TextDocumentPositionParams(fileuri.AbsPath(worktreePath, filePath), pos)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodSignatureHelp, params)
}

func (r *Forwarder[S]) Formatting(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	options domlsp.FormattingOptions,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.FormattingParams(fileuri.AbsPath(worktreePath, filePath), options)
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodFormatting, params)
}

func (r *Forwarder[S]) DocumentSymbol(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	params := outbound.DocumentSymbolParams(fileuri.AbsPath(worktreePath, filePath))
	return r.rawRequest(ctx, cwd, worktreePath, filePath, methodDocumentSymbol, params)
}

func (r *Forwarder[S]) locations(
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
	locs, err = client.LocationsFromResult(raw)
	if err != nil {
		return nil, err
	}
	return relLocations(worktreePath, locs), nil
}

func relLocations(
	worktreePath string,
	locations []span.Location,
) []span.Location {
	for i := range locations {
		locations[i].FilePath = fileuri.WorkspaceRelPath(worktreePath, locations[i].FilePath)
	}
	return locations
}

func relWorkspaceEdit(
	worktreePath string,
	edit domainedit.WorkspaceEdit,
) domainedit.WorkspaceEdit {
	if len(edit.Changes) == 0 {
		return edit
	}
	changes := make(map[string][]domainedit.TextEdit, len(edit.Changes))
	for path, edits := range edit.Changes {
		changes[fileuri.WorkspaceRelPath(worktreePath, path)] = edits
	}
	return domainedit.WorkspaceEdit{Changes: changes}
}
