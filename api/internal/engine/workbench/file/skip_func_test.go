package file_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngine_WatchHonoursIgnorePatterns(t *testing.T) {
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, "filtered", nil, []string{"*.log"}))
	require.NoError(t, engine.Watch(root, "open", nil, nil))
	seen := map[string]bool{}
	deadline := time.After(signalDeadline)
	tick := time.NewTicker(touchInterval)
	defer tick.Stop()

	for !seen["open"] {
		select {
		case sig := <-sink.signals:
			seen[sig.Target] = true
		case <-tick.C:
			writeFile(t, root, "a.log", "x")
		case <-deadline:
			require.FailNow(t, "no signal before the deadline")
		}
	}

	assert.False(t, seen["filtered"])
}
