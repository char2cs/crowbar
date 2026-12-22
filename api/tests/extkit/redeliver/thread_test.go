package redeliver_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
)

func TestRedeliverCausesEachThreadEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "created", event: "thread.created"},
		{name: "changed by a rename", event: "thread.changed"},
		{name: "moved to another folder", event: "thread.moved"},
		{name: "opened by a viewer", event: "thread.opened"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fixture.Subject(t, "")
			subj.Events = []string{tt.event}
			require.NoError(t, redeliver.Redeliver(ctx, sess, subj))
			require.Contains(t, model.ReadState(t, sess).Emitted, tt.event)
		})
	}
}
