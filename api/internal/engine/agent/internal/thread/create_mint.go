package thread

import (
	"context"
	"fmt"
)

func (t *Thread) Mint(
	ctx context.Context,
	spec CreateSpec,
) (
	Record,
	error,
) {
	if spec.Prompt != "" {
		return Record{}, fmt.Errorf("thread: mint %s: %w", spec.ID, ErrMintWithPrompt)
	}
	existing, found, err := t.existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	cwd, err := t.placedCwd(ctx, spec)
	if err != nil {
		return Record{}, err
	}
	return t.insert(ctx, spec, cwd, StateReady)
}
