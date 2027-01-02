package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type Removals interface {
	Run(
		ctx context.Context,
	) error
	Resume(
		ctx context.Context,
	) error
	Hold(
		ctx context.Context,
		req call.HoldRequest,
	) error
}

type holds struct {
	Removals
	finisher Finisher
}

func NewHolds(
	flow Removals,
	finisher Finisher,
) Removals {
	return &holds{Removals: flow, finisher: finisher}
}

func (h *holds) Hold(
	ctx context.Context,
	req call.HoldRequest,
) error {
	return h.finisher.Finish(ctx, func(ctx context.Context) error {
		return h.Removals.Hold(ctx, req)
	})
}
