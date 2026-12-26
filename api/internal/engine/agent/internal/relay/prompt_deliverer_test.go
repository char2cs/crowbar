package relay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type deliverFunc = func(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	providerID string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
)

func TestPromptDeliverer_DeliverReportsARefusal(t *testing.T) {
	refused := errors.New("refused")
	tests := []struct {
		name string
		bind func(*late.Late[deliverFunc], deliverFunc)
		want error
	}{
		{name: "the prompt refuses", bind: (*late.Late[deliverFunc]).Bind, want: refused},
		{name: "not yet bound", bind: leaveUnbound[deliverFunc], want: late.ErrUnbound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var send late.Late[deliverFunc]
			tc.bind(&send, refusingDelivery(refused))

			require.ErrorIs(t, relay.NewPrompts(&send).Deliver(t.Context(), "t1", "hi"), tc.want)
		})
	}
}

func TestPromptDeliverer_DeliverSendsUnderAFreshRequestID(t *testing.T) {
	var sent []string
	var send late.Late[deliverFunc]
	send.Bind(func(
		_ context.Context,
		threadID string,
		text string,
		requestID string,
		providerID string,
		chosen *selection.Chat,
	) (
		submission.Submission,
		error,
	) {
		assert.Empty(t, providerID)
		assert.Nil(t, chosen)
		sent = []string{threadID, text, requestID}
		return submission.Submission{}, nil
	})

	require.NoError(t, relay.NewPrompts(&send).Deliver(t.Context(), "t1", "and test it"))

	require.Len(t, sent, 3)
	assert.Equal(t, []string{"t1", "and test it"}, sent[:2])
	assert.NoError(t, uuid.Validate(sent[2]))
}

func refusingDelivery(
	refusal error,
) deliverFunc {
	return func(
		context.Context,
		string,
		string,
		string,
		string,
		*selection.Chat,
	) (
		submission.Submission,
		error,
	) {
		return submission.Submission{}, refusal
	}
}
