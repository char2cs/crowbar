package extkit_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestStreamReadUntil(t *testing.T) {
	ctx, session := openSession(t)
	stream, err := session.OpenStream(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, stream.Close()) }()
	require.NoError(t, stream.Subscribe("extension.changed"))
	frame, err := stream.ReadUntil(ctx, "extension.changed")
	require.NoError(t, err)
	require.True(t, frame.Is("extension.changed"))
}

func TestStreamReadUntilTimesOut(t *testing.T) {
	ctx, session := openSession(t)
	stream, err := session.OpenStream(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, stream.Close()) }()
	require.NoError(t, stream.Subscribe("other"))
	short, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_, err = stream.ReadUntil(short, "never")
	require.ErrorIs(t, err, extkit.ErrEventNotSeen)
}
