package watch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func TestTerminalWaits_AThreadNeverWaitingHasNoWait(t *testing.T) {
	got := watch.NewTerminalWaits(idleWatcher(t)).TerminalWait("t1")

	assert.Equal(t, terminal.Wait{}, got)
}
