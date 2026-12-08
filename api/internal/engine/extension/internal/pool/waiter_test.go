package pool_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestQueuedCallsRunWhenTheLaneInstanceFrees(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.Slot)
	waiting := r.call(pool.Slot)

	finish(t, first, firstDone)

	second := <-r.opener.started
	require.Equal(t, first.instance, second.instance)
	finish(t, second, waiting)
}
