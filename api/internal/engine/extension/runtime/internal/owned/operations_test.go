package owned

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type operationFake struct {
	wit.OperationsOperation
	drops int
	err   error
}

func (operation *operationFake) Drop(context.Context) (err error) {
	operation.drops++
	return operation.err
}

type operationsFake struct {
	wit.Operations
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
	result wit.Result[wit.OperationsOperation, wit.Error],
	err error,
) {
	if fake.failed {
		return wit.Result[wit.OperationsOperation, wit.Error]{Failed: true}, nil
	}
	return wit.Result[wit.OperationsOperation, wit.Error]{Ok: fake.operation}, nil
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
			set := New()
			operations := operationsFake{operation: &operationFake{}, failed: tt.failed}
			_, err := set.Wrap(wit.Imports{Operations: operations}).Operations.Start(context.Background(), "kind", "label", nil, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantLive > 0, set.Held())
		})
	}
}
