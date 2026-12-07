package model_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/model"
)

const expectedCap = 60 * time.Second

func TestCall_CancelledContextEndsTheWait(t *testing.T) {
	bridge := newBridge()
	_, peer := attach(bridge)
	ctx, cancel := context.WithCancel(context.Background())
	peer.onSend = func(map[string]any) { cancel() }

	_, err := bridge.Call(ctx, "chat1", "open", "", nil)
	require.ErrorIs(t, err, context.Canceled)
}

func TestCall_NoAnswerWithinTheCapEndsWithDeadline(t *testing.T) {
	var waited time.Duration
	expired := make(chan time.Time, 1)
	expired <- time.Time{}
	bridge := model.New(func(d time.Duration) <-chan time.Time {
		waited = d
		return expired
	}, errNoDesktop, errUnknownTab)
	attach(bridge)

	_, err := bridge.Call(context.Background(), "chat1", "open", "", nil)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, expectedCap, waited)
}
