package wit

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

type clockFake struct{}

func (clockFake) Now(
	context.Context,
) (
	datetime wallclock.Datetime,
	err error,
) {
	return wallclock.Datetime{}, nil
}

func (clockFake) Resolution(
	context.Context,
) (
	datetime wallclock.Datetime,
	err error,
) {
	return wallclock.Datetime{}, nil
}

func TestBindingsCaller(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	bindings, err := NewBindings(ctx, engine)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, bindings.Close(ctx)) })

	caller, err := bindings.Caller(ctx, clockFake{})

	require.NoError(t, err)
	require.NotNil(t, caller)
	require.NoError(t, caller.Close(ctx))
}
