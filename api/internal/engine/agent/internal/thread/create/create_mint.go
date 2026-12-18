package create

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func (o *Creator) Mint(
	ctx context.Context,
	spec Spec,
) (
	record.Record,
	error,
) {
	if spec.Prompt != "" {
		return record.Record{}, fmt.Errorf("thread: mint %s: %w", spec.ID, fault.ErrMintWithPrompt)
	}
	existing, found, err := o.Existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	cwd, err := o.placedCwd(ctx, spec)
	if err != nil {
		return record.Record{}, err
	}
	return o.insert(ctx, spec, cwd, state.Ready)
}
