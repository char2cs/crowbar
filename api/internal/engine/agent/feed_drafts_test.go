package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFeedDrafts_ASnapshotOfAnIdleThreadHasNoDeltas(t *testing.T) {
	w := newWorld(t)

	deltas := agent.NewFeedDrafts(w.agent).Snapshot("t1", ledger.State{})

	assert.Empty(t, deltas)
}
