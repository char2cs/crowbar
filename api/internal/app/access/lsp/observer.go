package lsp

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
