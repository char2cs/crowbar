package supplier

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type atomic struct {
	base portstore.Atomic[persisted.RevisionRecord, string]
}

func NewAtomic(
	base portstore.Atomic[persisted.RevisionRecord, string],
) eventhost.EmitAtomic {
	return atomic{base: base}
}

func (a atomic) Atomically(
	ctx context.Context,
	fn func(native any) error,
) error {
	err := a.base.Atomically(ctx, func(tx portstore.Tx[persisted.RevisionRecord, string]) error {
		return fn(tx.Native())
	})
	if err != nil {
		return fmt.Errorf("extension: emit atomically: %w", err)
	}
	return nil
}
