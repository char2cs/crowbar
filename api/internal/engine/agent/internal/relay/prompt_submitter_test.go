package relay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type sendFunc = func(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
) (
	submission.Submission,
	error,
)

const promptRequestID = "6f1c2f6e-3f0a-4c3e-8d0b-1a2b3c4d5e6f"

func TestPromptSubmitter_SubmitAndDeliverNeedALiveRunner(t *testing.T) {
	dead := errors.New("no live runner")
	tests := []struct {
		name string
		bind func(*late.Late[sendFunc], sendFunc)
		want error
	}{
		{name: "the prompt refuses", bind: (*late.Late[sendFunc]).Bind, want: dead},
		{name: "not yet bound", bind: leaveUnbound[sendFunc], want: late.ErrUnbound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var send late.Late[sendFunc]
			tc.bind(&send, refusingSend(dead))

			require.ErrorIs(t, relay.NewSubmit(&send)(t.Context(), "t1", "hi", promptRequestID), tc.want)
			require.ErrorIs(t, relay.NewPrompts(&send).Deliver(t.Context(), "t1", "hi"), tc.want)
		})
	}
}

func TestPromptSubmitter_SubmitReachesTheRunnersTerminal(t *testing.T) {
	var sent [][]string
	var send late.Late[sendFunc]
	send.Bind(func(
		_ context.Context,
		threadID string,
		text string,
		requestID string,
	) (
		submission.Submission,
		error,
	) {
		sent = append(sent, []string{threadID, text, requestID})
		return submission.Submission{}, nil
	})

	require.NoError(t, relay.NewSubmit(&send)(t.Context(), "t1", "ship it", promptRequestID))
	require.NoError(t, relay.NewPrompts(&send).Deliver(t.Context(), "t1", "and test it"))

	require.Len(t, sent, 2)
	assert.Equal(t, []string{"t1", "ship it", promptRequestID}, sent[0])
	assert.Equal(t, "and test it", sent[1][1])
	assert.NoError(t, uuid.Validate(sent[1][2]))
}

func refusingSend(
	refusal error,
) sendFunc {
	return func(
		context.Context,
		string,
		string,
		string,
	) (
		submission.Submission,
		error,
	) {
		return submission.Submission{}, refusal
	}
}

func leaveUnbound[T any](
	*late.Late[T],
	T,
) {
}
