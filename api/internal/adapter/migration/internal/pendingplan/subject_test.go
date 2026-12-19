package pendingplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/pendingfix"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_TargetsTheFolderOrElseTheSpace(t *testing.T) {
	written := pendingfix.WritePending(t, testutil.FixtureHome(t))

	tests := []struct {
		name   string
		space  string
		folder string
		target string
	}{
		{"a deleting project targets its space", "p1", "", "p1"},
		{"a deleting repo targets its folder", "p2", "r1", "r1"},
		{"a deleted workspace targets its folder", "p2", "t1", "t1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, found := pendingfix.OperationOn(written, tt.space, tt.folder)

			assert.True(t, found)
			assert.Equal(t, tt.target, op.Action.Target)
		})
	}
}
