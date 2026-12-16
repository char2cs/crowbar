package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type nativeAtomic struct {
	native any
	opened int
}

func (a *nativeAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	a.opened++
	return fn(a.native)
}

type txRecorder struct {
	txs     []any
	failure error
}

func (r *txRecorder) Emit(
	_ context.Context,
	tx any,
	_ event.Fact,
) error {
	r.txs = append(r.txs, tx)
	return r.failure
}

func TestTxEmitterEmit(t *testing.T) {
	supplied := "caller"
	tests := []struct {
		name    string
		tx      any
		wantTx  any
		opened  int
		failure error
	}{
		{name: "a caller transaction is used as given", tx: supplied, wantTx: supplied},
		{name: "no transaction opens a host one", tx: nil, wantTx: "host", opened: 1},
		{name: "a failure in the host transaction surfaces", tx: nil, wantTx: "host", opened: 1, failure: errors.New("boom")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inner := &txRecorder{failure: tt.failure}
			atomic := &nativeAtomic{native: "host"}

			err := contract.NewTxEmitter(inner, atomic).Emit(context.Background(), tt.tx, event.Fact{Name: "git.review-changed"})

			require.Equal(t, tt.failure, err)
			require.Equal(t, []any{tt.wantTx}, inner.txs)
			require.Equal(t, tt.opened, atomic.opened)
		})
	}
}
