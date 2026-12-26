package tracking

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

func (a accessor) DidOpen(
	ctx context.Context,
	threadID string,
	filePath string,
	languageID string,
	text string,
) error {
	cwd, err := a.cwd(ctx, threadID)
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
	cwd, err := a.cwd(ctx, threadID)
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
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidSave(ctx, cwd, cwd, filePath)
}
