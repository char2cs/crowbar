package witresult_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersFailureMapping(t *testing.T) {
	const prefix = ""
	tests := []struct {
		name string
		err  error
		want wittypes.Error
	}{
		{name: "conflict keeps the revision", err: storageop.Conflict{Revision: 7}, want: wittypes.ErrorConflict{Value: 7}},
		{
			name: "needs approval keeps the grant",
			err:  verdict.Denied{Denial: verdict.RequireApproval("git", "fs:read-write")},
			want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "fs:read-write"}},
		},
		{
			name: "refused keeps the reason",
			err:  verdict.Denied{Denial: verdict.Refuse("loop")},
			want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}},
		},
		{name: "full", err: ceiling.ErrFull, want: wittypes.ErrorFull{}},
		{name: "timeout", err: fault.ErrTimeout, want: wittypes.ErrorTimeout{}},
		{name: "cancelled", err: fault.ErrCancelled, want: wittypes.ErrorCancelled{}},
		{name: "invalid argument", err: problem.New(problem.InvalidArgument, "stale"), want: wittypes.ErrorInvalid{Value: prefix + "stale"}},
		{name: "not found", err: problem.New(problem.NotFound, "gone"), want: wittypes.ErrorNotFound{Value: prefix + "gone"}},
		{name: "forbidden", err: problem.New(problem.Forbidden, "no"), want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: prefix + "no"}}},
		{name: "a missing approval stays a denial", err: problem.New(problem.NeedsApproval, "grant missing"), want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: prefix + "grant missing"}}},
		{name: "another call's lease", err: problem.New(problem.OperationRunning, "held"), want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: prefix + "held"}}},
		{name: "unavailable", err: problem.New(problem.Unavailable, "down"), want: wittypes.ErrorUnavailable{Value: prefix + "down"}},
		{name: "anything else", err: errors.New("disk"), want: wittypes.ErrorFailed{Value: prefix + "disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, witresult.FoldersFailure(tt.err))
		})
	}
}
