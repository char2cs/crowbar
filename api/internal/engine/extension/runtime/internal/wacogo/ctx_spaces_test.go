package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type spacesSpy struct{ calls []string }

func (spy *spacesSpy) Get(
	context.Context,
	string,
) (
	result Result[SpaceInfo, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *spacesSpy) List(
	context.Context,
) (
	result []SpaceInfo,
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func TestCtxSpacesForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxSpaces{resolve: importsFrom}.Get(ctx, "")
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxSpaces{resolve: importsFrom}.List(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &spacesSpy{}
			ctx := WithImports(context.Background(), Imports{Spaces: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
