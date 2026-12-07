package terminal_test

import (
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestRenderer_FramesAreBinaryAndTagged(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)
	conn.send(t, map[string]any{"data": "echo tagged-$((1+1))\n"})

	frame := conn.awaitFrame(t, func(frame receivedFrame) bool { return len(frame.data) > 0 })

	assert.Equal(t, websocket.BinaryMessage, frame.kind)
	assert.Contains(t, []byte{terminal.FrameOutput, terminal.FrameSnapshot}, frame.data[0])
}
