package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type EmitAtomic interface {
	Atomically(
		ctx context.Context,
		fn func(native any) error,
	) error
}

type TxEmitter struct {
	inner  port.Emitter
	atomic EmitAtomic
}

func NewTxEmitter(
	inner port.Emitter,
	atomic EmitAtomic,
) *TxEmitter {
	return &TxEmitter{inner: inner, atomic: atomic}
}

func (e *TxEmitter) Emit(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	if tx != nil {
		return e.inner.Emit(ctx, tx, fact)
	}
	return e.atomic.Atomically(ctx, func(native any) error {
		return e.inner.Emit(ctx, native, fact)
	})
}
