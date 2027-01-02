package relay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type beginFunc = func(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) error

func TestPromptDeliverer_DeliverReportsARefusal(t *testing.T) {
	refused := errors.New("refused")
	tests := []struct {
		name string
		bind func(*late.Late[beginFunc], beginFunc)
		want error
	}{
		{name: "the prompt refuses", bind: (*late.Late[beginFunc]).Bind, want: refused},
		{name: "not yet bound", bind: leaveUnbound[beginFunc], want: late.ErrUnbound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var begin late.Late[beginFunc]
			tc.bind(&begin, refusingBegin(refused))

			require.ErrorIs(t, relay.NewPrompts(&begin).Deliver(t.Context(), "t1", "first", "hi"), tc.want)
		})
	}
}

func TestPromptDeliverer_DeliverKeepsTheRequestID(t *testing.T) {
	var sent []string
	var begin late.Late[beginFunc]
	begin.Bind(func(
		_ context.Context,
		threadID string,
		requestID string,
		text string,
	) error {
		sent = []string{threadID, requestID, text}
		return nil
	})

	require.NoError(t, relay.NewPrompts(&begin).Deliver(t.Context(), "t1", "first", "and test it"))

	assert.Equal(t, []string{"t1", "first", "and test it"}, sent)
}

func refusingBegin(
	refusal error,
) beginFunc {
	return func(
		context.Context,
		string,
		string,
		string,
	) error {
		return refusal
	}
}
