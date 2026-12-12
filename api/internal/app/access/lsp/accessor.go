package lsp

import (
	"context"
	"encoding/json"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type accessor struct {
	engine  workbench.Engine
	threads Threads
}

func (a accessor) session(
	ctx context.Context,
	threadID string,
) (
	cwd string,
	err error,
) {
	cwd, err = a.threads.Cwd(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("access: lsp: thread cwd: %w", err)
	}
	return cwd, nil
}

func (a accessor) Completion(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Completion(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) Hover(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Hover(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) SignatureHelp(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SignatureHelp(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) Definition(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	locs []domlsp.Location,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Definition(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) References(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	locs []domlsp.Location,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.References(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) Rename(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
	newName string,
) (
	edit domlsp.WorkspaceEdit,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return domlsp.WorkspaceEdit{}, err
	}
	return a.engine.Rename(ctx, cwd, cwd, filePath, pos, newName)
}

func (a accessor) CodeAction(
	ctx context.Context,
	threadID string,
	filePath string,
	rng domlsp.Range,
	diagnostics json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeAction(ctx, cwd, cwd, filePath, rng, diagnostics)
}

func (a accessor) CodeLens(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeLens(ctx, cwd, cwd, filePath)
}

func (a accessor) CodeLensResolve(
	ctx context.Context,
	threadID string,
	filePath string,
	lens json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeLensResolve(ctx, cwd, cwd, filePath, lens)
}

func (a accessor) SemanticTokens(
	ctx context.Context,
	threadID string,
	filePath string,
	previousResultID string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokens(ctx, cwd, cwd, filePath, previousResultID)
}

func (a accessor) SemanticTokensRange(
	ctx context.Context,
	threadID string,
	filePath string,
	rng domlsp.Range,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokensRange(ctx, cwd, cwd, filePath, rng)
}

func (a accessor) DocumentSymbol(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.DocumentSymbol(ctx, cwd, cwd, filePath)
}

func (a accessor) ExecuteCommand(
	ctx context.Context,
	threadID string,
	filePath string,
	command string,
	arguments json.RawMessage,
) (
	result domlsp.CommandResult,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return domlsp.CommandResult{}, err
	}
	return a.engine.ExecuteCommand(ctx, cwd, cwd, filePath, command, arguments)
}

func (a accessor) Formatting(
	ctx context.Context,
	threadID string,
	filePath string,
	options domlsp.FormattingOptions,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Formatting(ctx, cwd, cwd, filePath, options)
}

func (a accessor) DidOpen(
	ctx context.Context,
	threadID string,
	filePath string,
	languageID string,
	text string,
) error {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidOpen(ctx, cwd, cwd, filePath, languageID, text)
}

func (a accessor) DidChange(
	ctx context.Context,
	threadID string,
	filePath string,
	text string,
) error {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidChange(ctx, cwd, cwd, filePath, text)
}

func (a accessor) DidSave(
	ctx context.Context,
	threadID string,
	filePath string,
) error {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidSave(ctx, cwd, cwd, filePath)
}

func (a accessor) DidClose(
	ctx context.Context,
	threadID string,
	filePath string,
) error {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidClose(ctx, cwd, cwd, filePath)
}

func (a accessor) Diagnostics(
	ctx context.Context,
	threadID string,
) (
	diags []domlsp.Diagnostic,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.DiagnosticsSnapshot(cwd), nil
}

func (a accessor) Status(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return domlsp.ServerStatus{}, err
	}
	return a.engine.Status(cwd, filePath), nil
}

func (a accessor) Restart(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	cwd, err := a.session(ctx, threadID)
	if err != nil {
		return domlsp.ServerStatus{}, err
	}
	return a.engine.Restart(ctx, cwd, filePath)
}
