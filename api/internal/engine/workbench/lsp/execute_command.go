package lsp

import (
	"context"
	"encoding/json"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
)

const (
	methodCodeAction      = "textDocument/codeAction"
	methodCodeLens        = "textDocument/codeLens"
	methodCodeLensResolve = "codeLens/resolve"
)

type executeCommand[S interface {
	manager.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
	CanExecute(
		command string,
	) bool
	ExecuteCommand(
		ctx context.Context,
		params any,
	) (json.RawMessage, []json.RawMessage, error)
}] struct {
	served *requests[S]
}

func (c *executeCommand[S]) ExecuteCommand(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	command string,
	arguments json.RawMessage,
) (
	out domlsp.CommandResult,
	err error,
) {
	out = domlsp.CommandResult{Edits: []json.RawMessage{}}
	params := convert.ExecuteCommandParams(command, arguments)
	_, err = c.served.serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) error {
		if !srv.CanExecute(command) {
			return fmt.Errorf("%w: the language server does not run %q", problem.ErrInvalidArgument, command)
		}
		result, edits, runErr := srv.ExecuteCommand(reqCtx, params)
		if runErr != nil {
			return runErr
		}
		out.Result = result
		for _, edit := range edits {
			out.Edits = append(out.Edits, convert.RelWorkspaceEdit(worktreePath, edit))
		}
		return nil
	})
	if err != nil {
		return domlsp.CommandResult{}, fmt.Errorf("lsp: execute command %s: %w", command, err)
	}
	return out, nil
}

func (c *executeCommand[S]) CodeAction(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	rng span.Range,
	diagnostics json.RawMessage,
) (
	out json.RawMessage,
	err error,
) {
	params := convert.CodeActionParams(absFilePath(worktreePath, filePath), rng, diagnostics)
	return c.commandRequest(ctx, cwd, worktreePath, filePath, methodCodeAction, params,
		func(
			raw json.RawMessage,
			canRun func(string) bool,
		) json.RawMessage {
			return convert.ClientCodeActions(worktreePath, raw, canRun)
		})
}

func (c *executeCommand[S]) CodeLens(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	out json.RawMessage,
	err error,
) {
	params := convert.DocumentSymbolParams(absFilePath(worktreePath, filePath))
	return c.commandRequest(ctx, cwd, worktreePath, filePath, methodCodeLens, params,
		convert.ClientLenses)
}

func (c *executeCommand[S]) CodeLensResolve(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	lens json.RawMessage,
) (
	out json.RawMessage,
	err error,
) {
	return c.commandRequest(ctx, cwd, worktreePath, filePath, methodCodeLensResolve, lens,
		convert.ClientLenses)
}

func (c *executeCommand[S]) commandRequest(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
	toClient func(raw json.RawMessage, canRun func(string) bool) json.RawMessage,
) (
	out json.RawMessage,
	err error,
) {
	_, err = c.served.serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) error {
		raw, requestErr := srv.Request(reqCtx, method, params)
		if requestErr != nil || len(raw) == 0 {
			return requestErr
		}
		out = toClient(raw, srv.CanExecute)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("lsp: %s: %w", method, err)
	}
	return out, nil
}
