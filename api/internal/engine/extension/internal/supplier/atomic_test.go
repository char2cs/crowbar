package supplier_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type transaction struct {
	portstore.Tx[persisted.RevisionRecord, string]
	native any
}

func (t transaction) Native() any {
	return t.native
}

type base struct {
	native  any
	failure error
}

func (b base) Atomically(
	_ context.Context,
	fn func(tx portstore.Tx[persisted.RevisionRecord, string]) error,
) error {
	if b.failure != nil {
		return b.failure
	}
	return fn(transaction{native: b.native})
}

type atomicCase struct {
	name    string
	base    base
	inside  error
	wantErr error
}

func TestAtomic_AtomicallyHandsOverTheNativeTransaction(t *testing.T) {
	refused := errors.New("refused")
	tests := []atomicCase{
		{name: "the native transaction reaches the callback", base: base{native: "tx-1"}},
		{name: "the callback error is wrapped", base: base{native: "tx-1"}, inside: refused, wantErr: refused},
		{name: "a failing base is wrapped", base: base{failure: refused}, wantErr: refused},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c atomicCase) check(t *testing.T) {
	var got any

	err := supplier.NewAtomic(c.base).Atomically(t.Context(), func(native any) error {
		got = native
		return c.inside
	})

	require.ErrorIs(t, err, c.wantErr)
	if c.base.failure == nil {
		require.Equal(t, c.base.native, got)
	}
}
