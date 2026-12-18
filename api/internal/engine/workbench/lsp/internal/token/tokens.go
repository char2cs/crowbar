package token

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/outbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const (
	methodSemanticTokensFull  = "textDocument/semanticTokens/full"
	methodSemanticTokensDelta = "textDocument/semanticTokens/full/delta"
	methodSemanticTokensRange = "textDocument/semanticTokens/range"
)

type Tokens[S interface {
	launch.Server
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
	SemanticTokens() semtok.Support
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
	SemanticTokens() semtok.Support
}](
	served *request.Forwarder[S],
) *Tokens[S] {
	return &Tokens[S]{served: served}
}

func (t *Tokens[S]) SemanticTokens(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	previousResultID string,
) (
	out json.RawMessage,
	err error,
) {
	path := fileuri.AbsPath(worktreePath, filePath)
	_, err = t.served.Serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) (fetchErr error) {
		support := srv.SemanticTokens()
		if !support.Full() {
			return nil
		}
		out, fetchErr = t.fetch(reqCtx, srv, support, path, previousResultID)
		return fetchErr
	})
	if err != nil {
		return nil, fmt.Errorf("lsp: semantic tokens: %w", err)
	}
	return out, nil
}

func (t *Tokens[S]) SemanticTokensRange(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	rng domlsp.Range,
) (
	out json.RawMessage,
	err error,
) {
	params := outbound.SemanticTokensRangeParams(fileuri.AbsPath(worktreePath, filePath), rng)
	_, err = t.served.Serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) (rangeErr error) {
		support := srv.SemanticTokens()
		if !support.Range() {
			return nil
		}
		raw, rangeErr := srv.Request(reqCtx, methodSemanticTokensRange, params)
		if rangeErr != nil {
			return rangeErr
		}
		out, rangeErr = support.Remap(raw)
		return rangeErr
	})
	if err != nil {
		return nil, fmt.Errorf("lsp: semantic tokens range: %w", err)
	}
	return out, nil
}

func (t *Tokens[S]) fetch(
	ctx context.Context,
	srv S,
	support semtok.Support,
	path string,
	previousResultID string,
) (
	out json.RawMessage,
	err error,
) {
	out, usable, err := t.delta(ctx, srv, support, path, previousResultID)
	if usable || err != nil {
		return out, err
	}
	raw, err := srv.Request(ctx, methodSemanticTokensFull, outbound.DocumentSymbolParams(path))
	if err != nil {
		return nil, err
	}
	return support.Remap(raw)
}

func (t *Tokens[S]) delta(
	ctx context.Context,
	srv S,
	support semtok.Support,
	path string,
	previousResultID string,
) (
	out json.RawMessage,
	usable bool,
	err error,
) {
	noBaseline := previousResultID == "" || !support.Delta()
	if noBaseline {
		return nil, false, nil
	}
	raw, err := srv.Request(ctx, methodSemanticTokensDelta,
		outbound.SemanticTokensDeltaParams(path, previousResultID))
	serverRefused := err != nil && ctx.Err() == nil
	if serverRefused {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	out, err = support.Remap(raw)
	if errors.Is(err, semtok.ErrMisalignedDelta) {
		return nil, false, nil
	}
	return out, true, err
}
