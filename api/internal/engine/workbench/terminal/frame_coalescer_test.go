package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFrameCoalescer_DeliversLargeOutputThenExit(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(),
		[]string{"/bin/sh", "-c", "read go; i=0; while [ $i -lt 200 ]; do echo line-$i; i=$((i+1)); done; true"},
		os.Environ(), nil,
	)
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- engine.Attach(context.Background(), id, conn, conn) }()

	conn.send(t, map[string]any{"data": "\n"})

	var seen strings.Builder
	exit := conn.awaitFrame(t, func(frame receivedFrame) bool {
		seen.Write(frame.data)
		return frame.kind == websocket.TextMessage
	})
	assert.JSONEq(t, `{"type":"exit","code":0}`, string(exit.data))
	assert.Contains(t, seen.String(), "line-0")
	assert.Contains(t, seen.String(), "line-199")
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}
