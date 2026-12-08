package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type operationFake struct {
	OperationsOperation
	drops int
}

func (operation *operationFake) Drop(context.Context) (err error) {
	operation.drops++
	return nil
}

type operationsFake struct {
	Operations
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
	result Result[OperationsOperation, Error],
	err error,
) {
	if fake.failed {
		return Result[OperationsOperation, Error]{Failed: true}, nil
	}
	return Result[OperationsOperation, Error]{Ok: fake.operation}, nil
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
			set := newHandleSet()
			operations := operationsFake{operation: &operationFake{}, failed: tt.failed}
			_, err := set.wrap(Imports{Operations: operations}).Operations.Start(context.Background(), "kind", "label", nil, nil)
			require.NoError(t, err)
			require.Len(t, set.live, tt.wantLive)
		})
	}
}
