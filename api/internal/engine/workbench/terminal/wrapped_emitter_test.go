package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWrappedEmitter_StreamsDiffsAfterTheSnapshot(t *testing.T) {
	engine := newEngine(t)
	_, conn, _ := startShell(t, engine)

	conn.send(t, map[string]any{"data": "echo one-$((1+0))\n"})
	conn.awaitOutput(t, "one-1")
	conn.send(t, map[string]any{"data": "echo two-$((1+1))\n"})
	conn.awaitOutput(t, "two-2")

	assert.Len(t, engine.ListSessions(), 1)
}
