package lsp

import (
	"context"
)

type openerEngine interface {
	DidOpen(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		languageID string,
		text string,
	) error
	DidChange(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		text string,
	) error
	DidSave(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) error
}
