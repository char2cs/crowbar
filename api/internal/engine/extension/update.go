package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) update(
	ctx context.Context,
	unpacked bundle.Unpacked,
) error {
	_, ask, storage, err := e.offerOf(unpacked)
	if err != nil {
		return err
	}
	if err = e.registry.Stage(ctx, candidateOf(unpacked, storage)); err != nil {
		return err
	}
	verdict, err := e.registry.Grants().Update(ctx, unpacked.ID, ask)
	if err != nil || verdict == registry.VerdictReviewRequired {
		return err
	}
	return e.apply(ctx, unpacked)
}

func (e *Extension) offerOf(
	unpacked bundle.Unpacked,
) (
	offer registry.Offer,
	ask registry.Ask,
	storage int,
	err error,
) {
	return registry.NewReader(e.unpacker.Pinned(unpacked.Version)).Read(unpacked)
}
