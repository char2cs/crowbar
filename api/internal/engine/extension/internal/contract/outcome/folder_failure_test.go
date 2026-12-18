package outcome_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersFailureMapping(t *testing.T) {
	const prefix = "contract: folders upsert repo:/work/a: "
	tests := []struct {
		name string
		err  error
		want runtime.Error
	}{
		{name: "conflict keeps the revision", err: fault.Conflict{Revision: 7}, want: runtime.ErrorConflict{Value: 7}},
		{
			name: "needs approval keeps the grant",
			err:  verdict.Denied{Denial: verdict.NeedsApproval{Grant: "fs:read-write"}},
			want: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "fs:read-write"}},
		},
		{
			name: "refused keeps the reason",
			err:  verdict.Denied{Denial: verdict.Refused{Reason: "loop"}},
			want: foldertest.Refused("loop"),
		},
		{name: "full", err: ceiling.ErrFull, want: runtime.ErrorFull{}},
		{name: "timeout", err: ceiling.ErrTimeout, want: runtime.ErrorTimeout{}},
		{name: "cancelled", err: fault.ErrCancelled, want: runtime.ErrorCancelled{}},
		{name: "invalid argument", err: problem.New(problem.InvalidArgument, "stale"), want: runtime.ErrorInvalid{Value: prefix + "stale"}},
		{name: "not found", err: problem.New(problem.NotFound, "gone"), want: runtime.ErrorNotFound{Value: prefix + "gone"}},
		{name: "forbidden", err: problem.New(problem.Forbidden, "no"), want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: prefix + "no"}}},
		{name: "another call's lease", err: problem.New(problem.OperationRunning, "held"), want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: prefix + "held"}}},
		{name: "unavailable", err: problem.New(problem.Unavailable, "down"), want: runtime.ErrorUnavailable{Value: prefix + "down"}},
		{name: "anything else", err: foldertest.AssertErr("disk"), want: runtime.ErrorFailed{Value: prefix + "disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld()
			w.UpsertErr = tt.err

			result, err := w.Api().Upsert(w.UserCtx(t), foldertest.ReadySpec(foldertest.RepoKey, "/work/a"), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want, foldertest.WiredError(t, result.Err))
		})
	}
}
