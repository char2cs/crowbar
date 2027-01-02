package wake_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay/wake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
)

type touchedThreads struct {
	store.Changes
	ids []string
}

func (t *touchedThreads) Touch(
	_ context.Context,
	threadID string,
) {
	t.ids = append(t.ids, threadID)
}

func TestWaitPublisher_WakesTheQueueOnceTheTerminalStopsWaiting(t *testing.T) {
	tests := []struct {
		name string
		wait terminal.Wait
		want []string
	}{
		{"the wait is over", terminal.Wait{}, []string{"t1"}},
		{"the terminal waits", terminal.Wait{Waiting: true}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			woken, touched := &wokenQueues{}, &touchedThreads{}
			var queue late.Late[due.Drive]
			var changes late.Late[store.Changes]
			queue.Bind(woken)
			changes.Bind(touched)

			wake.NewWaitPublisher(&changes, &queue)("t1", tc.wait)

			assert.Equal(t, tc.want, woken.ids)
			assert.Equal(t, []string{"t1"}, touched.ids)
		})
	}
}
