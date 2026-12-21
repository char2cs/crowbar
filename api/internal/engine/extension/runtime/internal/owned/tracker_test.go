package owned

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var errReleaseFailed = errors.New("release failed")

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
	return witabi.Result[witoperations.Operation, wittypes.Error]{Ok: fake.operation}, nil
}

func trackedSet(
	t *testing.T,
	fakes []*operationFake,
	forgotten int,
) (
	set Set,
) {
	t.Helper()
	ctx := context.Background()
	set = New()
	for index, fake := range fakes {
		result, err := set.Wrap(wit.Imports{Operations: operationsFake{operation: fake}}).Operations.Start(ctx, "kind", "label", nil, nil)
		require.NoError(t, err)
		if index < forgotten {
			require.NoError(t, result.Ok.Drop(ctx))
		}
	}
	return set
}

func dropCounts(fakes []*operationFake) (counts []int) {
	for _, fake := range fakes {
		counts = append(counts, fake.drops)
	}
	return counts
}

func TestSetReleaseAll(t *testing.T) {
	tests := []struct {
		name       string
		fakes      []*operationFake
		forgotten  int
		wantErr    error
		wantCounts []int
	}{
		{name: "nothing tracked"},
		{name: "every tracked handle", fakes: []*operationFake{{}, {}}, wantCounts: []int{1, 1}},
		{name: "forgotten handle is skipped", fakes: []*operationFake{{}, {}}, forgotten: 1, wantCounts: []int{1, 1}},
		{name: "errors are joined", fakes: []*operationFake{{err: errReleaseFailed}, {}}, wantErr: errReleaseFailed, wantCounts: []int{1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := trackedSet(t, tt.fakes, tt.forgotten)
			require.ErrorIs(t, set.ReleaseAll(context.Background()), tt.wantErr)
			require.False(t, set.Held())
			require.Equal(t, tt.wantCounts, dropCounts(tt.fakes))
			require.NoError(t, set.ReleaseAll(context.Background()))
		})
	}
}

func TestSetHeld(t *testing.T) {
	tests := []struct {
		name      string
		fakes     []*operationFake
		forgotten int
		want      bool
	}{
		{name: "nothing tracked"},
		{name: "tracked handle", fakes: []*operationFake{{}}, want: true},
		{name: "every handle forgotten", fakes: []*operationFake{{}, {}}, forgotten: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, trackedSet(t, tt.fakes, tt.forgotten).Held())
		})
	}
}
