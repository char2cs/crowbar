package command

import (
	"context"
	"encoding/json"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/outbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
)

const (
	methodCodeAction      = "textDocument/codeAction"
	methodCodeLens        = "textDocument/codeLens"
	methodCodeLensResolve = "codeLens/resolve"
)

type Command[S interface {
	launch.Server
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
	served *request.Forwarder[S]
}

func New[S interface {
	launch.Server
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
}](
	served *request.Forwarder[S],
) *Command[S] {
	return &Command[S]{served: served}
}

func (c *Command[S]) ExecuteCommand(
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
	params := outbound.ExecuteCommandParams(command, arguments)
	_, err = c.served.Serve(ctx, cwd, worktreePath, filePath, func(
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
			out.Edits = append(out.Edits, client.RelWorkspaceEdit(worktreePath, edit))
		}
		return nil
	})
	if err != nil {
		return domlsp.CommandResult{}, fmt.Errorf("lsp: execute command %s: %w", command, err)
	}
	return out, nil
}

func (c *Command[S]) CodeAction(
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
	params := outbound.CodeActionParams(fileuri.AbsPath(worktreePath, filePath), rng, diagnostics)
	return c.commandRequest(ctx, cwd, worktreePath, filePath, methodCodeAction, params,
		func(
			raw json.RawMessage,
			canRun func(string) bool,
		) json.RawMessage {
			return client.ClientCodeActions(worktreePath, raw, canRun)
		})
}

func (c *Command[S]) CodeLens(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	out json.RawMessage,
	err error,
) {
	params := outbound.DocumentSymbolParams(fileuri.AbsPath(worktreePath, filePath))
	return c.commandRequest(ctx, cwd, worktreePath, filePath, methodCodeLens, params,
		client.ClientLenses)
}

func (c *Command[S]) CodeLensResolve(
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
		client.ClientLenses)
}

func (c *Command[S]) commandRequest(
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
	_, err = c.served.Serve(ctx, cwd, worktreePath, filePath, func(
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
