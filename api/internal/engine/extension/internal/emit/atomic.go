package emit

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type atomic struct {
	base portstore.Atomic[decoration.RevisionRecord, string]
}

func NewAtomic(
	base portstore.Atomic[decoration.RevisionRecord, string],
) contract.EmitAtomic {
	return atomic{base: base}
}

func (a atomic) Atomically(
	ctx context.Context,
	fn func(native any) error,
) error {
	err := a.base.Atomically(ctx, func(tx portstore.Tx[decoration.RevisionRecord, string]) error {
		return fn(tx.Native())
	})
	if err != nil {
		return fmt.Errorf("extension: emit atomically: %w", err)
	}
	return nil
}
