package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFoldersFailureMapping(t *testing.T) {
	const prefix = "contract: folders upsert repo:/work/a: "
	tests := []struct {
		name string
		err  error
		want wit.Error
	}{
		{name: "conflict keeps the revision", err: model.Conflict{Revision: 7}, want: wit.ErrorConflict{Value: 7}},
		{
			name: "needs approval keeps the grant",
			err:  model.Denied{Denial: model.NeedsApproval{Grant: "fs:read-write"}},
			want: wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: "fs:read-write"}},
		},
		{
			name: "refused keeps the reason",
			err:  model.Denied{Denial: model.Refused{Reason: "loop"}},
			want: refused("loop"),
		},
		{name: "full", err: model.ErrFull, want: wit.ErrorFull{}},
		{name: "timeout", err: model.ErrTimeout, want: wit.ErrorTimeout{}},
		{name: "cancelled", err: model.ErrCancelled, want: wit.ErrorCancelled{}},
		{name: "invalid argument", err: problem.New(problem.InvalidArgument, "stale"), want: wit.ErrorInvalid{Value: prefix + "stale"}},
		{name: "not found", err: problem.New(problem.NotFound, "gone"), want: wit.ErrorNotFound{Value: prefix + "gone"}},
		{name: "forbidden", err: problem.New(problem.Forbidden, "no"), want: wit.ErrorDenied{Value: wit.DenialRefused{Value: prefix + "no"}}},
		{name: "another call's lease", err: problem.New(problem.OperationRunning, "held"), want: wit.ErrorDenied{Value: wit.DenialRefused{Value: prefix + "held"}}},
		{name: "unavailable", err: problem.New(problem.Unavailable, "down"), want: wit.ErrorUnavailable{Value: prefix + "down"}},
		{name: "anything else", err: assertErr("disk"), want: wit.ErrorFailed{Value: prefix + "disk"}},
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
