package operation

import (
	"context"
	"testing"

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
