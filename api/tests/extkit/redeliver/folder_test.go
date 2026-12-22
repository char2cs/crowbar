package redeliver_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
)

func TestRedeliverCausesEachFolderAndFileEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "an owned folder is deleted", event: "folder.deleted"},
		{name: "a file is written in the space", event: "fs.changed"},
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
