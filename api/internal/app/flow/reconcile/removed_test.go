package reconcile_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func folderDeleted(
	id string,
) event.Fact {
	return event.Fact{Name: event.FolderDeleted, Target: id, Space: spaceID}
}

func TestFolderDeletedReportsDecorationFailure(t *testing.T) {
	r := newRig(t, treeOf())
	r.decorations.deleteErr = errors.New("boom")

	assert.Error(t, r.deliver(t, folderDeleted("wt")))
}

func TestSpaceClosedDropsFileDecorations(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{name: "closing a Space clears its file decorations"},
		{name: "a failure is reported", err: errors.New("boom"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			r.decorations.closeErr = tc.err

			err := r.deliver(t, event.Fact{Name: event.SpaceClosed, Target: spaceID})

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, []string{spaceID}, r.decorations.closed)
		})
	}
}
