package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersFailureMapping(t *testing.T) {
	const prefix = "contract: folders upsert repo:/work/a: "
	tests := []struct {
		name string
		err  error
		want wittypes.Error
	}{
		{name: "conflict keeps the revision", err: storageop.Conflict{Revision: 7}, want: wittypes.ErrorConflict{Value: 7}},
		{
			name: "needs approval keeps the grant",
			err:  verdict.Denied{Denial: verdict.NeedsApproval{Grant: "fs:read-write"}},
			want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "fs:read-write"}},
		},
		{
			name: "refused keeps the reason",
			err:  verdict.Denied{Denial: verdict.Refused{Reason: "loop"}},
			want: refused("loop"),
		},
		{name: "full", err: ceiling.ErrFull, want: wittypes.ErrorFull{}},
		{name: "timeout", err: fault.ErrTimeout, want: wittypes.ErrorTimeout{}},
		{name: "cancelled", err: fault.ErrCancelled, want: wittypes.ErrorCancelled{}},
		{name: "invalid argument", err: problem.New(problem.InvalidArgument, "stale"), want: wittypes.ErrorInvalid{Value: prefix + "stale"}},
		{name: "not found", err: problem.New(problem.NotFound, "gone"), want: wittypes.ErrorNotFound{Value: prefix + "gone"}},
		{name: "forbidden", err: problem.New(problem.Forbidden, "no"), want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: prefix + "no"}}},
		{name: "another call's lease", err: problem.New(problem.OperationRunning, "held"), want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: prefix + "held"}}},
		{name: "unavailable", err: problem.New(problem.Unavailable, "down"), want: wittypes.ErrorUnavailable{Value: prefix + "down"}},
		{name: "anything else", err: assertErr("disk"), want: wittypes.ErrorFailed{Value: prefix + "disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.upsertErr = tt.err

			result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, "/work/a"), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}
