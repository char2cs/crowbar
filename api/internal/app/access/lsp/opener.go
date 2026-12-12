package lsp

import (
	"context"
)

type Opener interface {
	DidOpen(
		ctx context.Context,
		threadID string,
		filePath string,
		languageID string,
		text string,
	) error
	DidChange(
		ctx context.Context,
		threadID string,
		filePath string,
		text string,
	) error
	DidSave(
		ctx context.Context,
		threadID string,
		filePath string,
	) error
}
