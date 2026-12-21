package operation

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type operationFake struct {
	witoperations.Operation
	drops int
	err   error
}

func (operation *operationFake) Drop(context.Context) (err error) {
	operation.drops++
	return operation.err
}

type operationsFake struct {
	witoperations.Host
	operation *operationFake
	failed    bool
}

func (fake operationsFake) Start(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	if fake.failed {
		return witabi.Result[witoperations.Operation, wittypes.Error]{Failed: true}, nil
	}
	return witabi.Result[witoperations.Operation, wittypes.Error]{Ok: fake.operation}, nil
}

func TestOwnedOperationsStart(t *testing.T) {
	tests := []struct {
		name     string
		failed   bool
		wantLive int
	}{
		{name: "started operation is tracked", wantLive: 1},
		{name: "failed start tracks nothing", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := newLedger()
			operations := operationsFake{operation: &operationFake{}, failed: tt.failed}
			_, err := Wrap(operations, set).Start(context.Background(), "kind", "label", nil, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantLive > 0, set.Held())
		})
	}
}

type ledgerFake struct {
	live map[lease.Handle]struct{}
}

func newLedger() (ledger *ledgerFake) {
	return &ledgerFake{live: map[lease.Handle]struct{}{}}
}

func (ledger *ledgerFake) Track(handle lease.Handle) {
	ledger.live[handle] = struct{}{}
}

func (ledger *ledgerFake) Forget(handle lease.Handle) {
	delete(ledger.live, handle)
}

func (ledger *ledgerFake) Held() (held bool) {
	return len(ledger.live) > 0
}

func (ledger *ledgerFake) ReleaseAll(ctx context.Context) (err error) {
	for handle := range ledger.live {
		err = errors.Join(err, handle.Release(ctx))
	}
	clear(ledger.live)
	return err
}
