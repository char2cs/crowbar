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
		name  string
		bound bool
		want  []string
	}{
		{name: "bound to the snapshot", bound: true, want: []string{"t1", "t1"}},
		{name: "not yet bound drops the touch"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			touched := &touchedThreads{}
			changes := changesBinding(touched, tc.bound)

			relay.NewSnapshotTouch(changes).Touch(t.Context(), "t1")
			relay.NewWaitPublisher(changes)("t1", terminal.Wait{})

			assert.Equal(t, tc.want, touched.ids)
		})
	}
}

func changesBinding(
	touched *touchedThreads,
	bound bool,
) (
	changes *late.Late[store.Changes],
) {
	changes = &late.Late[store.Changes]{}
	if bound {
		changes.Bind(touched)
	}
	return changes
}
