package harness

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type answeringCaller struct {
	calls int
}

func (c *answeringCaller) Call(
	context.Context,
	string,
	map[string]any,
) (
	client.Response,
	error,
) {
	c.calls++
	return client.Response{Status: 200, Body: []byte(`{"data":{}}`)}, nil
}

type immediateClock struct{}

func (immediateClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (immediateClock) Ticker(
	time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	channel := make(chan time.Time, 1)
	channel <- time.Unix(0, 0)
	return channel, func() {}
}

func TestUntilPollsUntilTheResponseIsReady(t *testing.T) {
	caller := &answeringCaller{}
	polls := 0
	ready := func(client.Response) bool {
		polls++
		return polls == 2
	}

	err := Until(t.Context(), Flow{Caller: caller, Clock: immediateClock{}}, "home.thread.get", nil, ready)

	require.NoError(t, err)
	assert.Equal(t, 2, caller.calls)
}

func TestUntilGivesUpWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	caller := &answeringCaller{}

	err := Until(ctx, Flow{Caller: caller, Clock: immediateClock{}}, "home.thread.get", nil, func(client.Response) bool { return false })

	require.ErrorIs(t, err, ErrNotReady)
}
