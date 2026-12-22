package stream_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/stream"
)

func TestStreamReadUntil(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	feed, err := stream.OpenStream(ctx, sess)
	require.NoError(t, err)
	defer func() { require.NoError(t, feed.Close()) }()
	require.NoError(t, feed.Subscribe("extension.changed"))
	frame, err := feed.ReadUntil(ctx, "extension.changed")
	require.NoError(t, err)
	require.True(t, frame.Is("extension.changed"))
}

func TestStreamReadUntilTimesOut(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	feed, err := stream.OpenStream(ctx, sess)
	require.NoError(t, err)
	defer func() { require.NoError(t, feed.Close()) }()
	require.NoError(t, feed.Subscribe("other"))
	short, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_, err = feed.ReadUntil(short, "never")
	require.ErrorIs(t, err, stream.ErrEventNotSeen)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
