package wake_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay/wake"
)

type wokenQueues struct {
	due.Drive
	ids []string
}

func (w *wokenQueues) Later(
	_ context.Context,
	threadID string,
) {
	w.ids = append(w.ids, threadID)
}

func TestQueueWake_BeforeThereIsAQueueNothingIsWoken(t *testing.T) {
	var queue late.Late[due.Drive]

	assert.NotPanics(t, func() { wake.NewQueueWake(&queue)(t.Context(), "t1") })
}
