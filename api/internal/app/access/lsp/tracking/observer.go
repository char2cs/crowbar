package tracking

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Observer interface {
	DidClose(
		ctx context.Context,
		threadID string,
		filePath string,
	) error
	Diagnostics(
		ctx context.Context,
		threadID string,
	) ([]domlsp.Diagnostic, error)
	Status(
		ctx context.Context,
		threadID string,
		filePath string,
	) (domlsp.ServerStatus, error)
}

func (a accessor) DidClose(
	ctx context.Context,
	threadID string,
	filePath string,
) error {
	cwd, err := a.cwd(ctx, threadID)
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
	cwd, err := a.cwd(ctx, threadID)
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
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return domlsp.ServerStatus{}, err
	}
	return a.engine.Status(cwd, filePath), nil
}
