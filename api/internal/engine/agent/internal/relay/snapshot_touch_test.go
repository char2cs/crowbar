package relay_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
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

func TestSnapshotTouch_TouchingAThreadRepublishesItsSnapshot(t *testing.T) {
	tests := []struct {
		name string
		bind func(*late.Late[store.Changes], store.Changes)
		want []string
	}{
		{name: "bound to the snapshot", bind: (*late.Late[store.Changes]).Bind, want: []string{"t1", "t1"}},
		{name: "not yet bound drops the touch", bind: leaveUnbound[store.Changes]},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			touched := &touchedThreads{}
			var changes late.Late[store.Changes]
			tc.bind(&changes, touched)

			relay.NewSnapshotTouch(&changes).Touch(t.Context(), "t1")
			relay.NewWaitPublisher(&changes)("t1", terminal.Wait{})

			assert.Equal(t, tc.want, touched.ids)
		})
	}
}
