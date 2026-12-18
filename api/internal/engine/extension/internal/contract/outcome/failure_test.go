package outcome_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestStorageFailureMapsEveryKindOfError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want runtime.Error
	}{
		{name: "refused", err: verdict.Denied{Denial: verdict.Refused{Reason: "no"}}, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "no"}}},
		{name: "needs approval", err: verdict.Denied{Denial: verdict.NeedsApproval{Grant: "fs"}}, want: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "fs"}}},
		{name: "unavailable", err: fault.Unavailable{Reason: "rate"}, want: runtime.ErrorUnavailable{Value: "rate"}},
		{name: "invalid", err: fault.Invalid{Reason: "bad"}, want: runtime.ErrorInvalid{Value: "bad"}},
		{name: "not found", err: fault.NotFound{What: "x"}, want: runtime.ErrorNotFound{Value: "x"}},
		{name: "conflict", err: fault.Conflict{Revision: 3}, want: runtime.ErrorConflict{Value: 3}},
		{name: "timeout", err: ceiling.ErrTimeout, want: runtime.ErrorTimeout{}},
		{name: "cancelled", err: fault.ErrCancelled, want: runtime.ErrorCancelled{}},
		{name: "full", err: ceiling.ErrFull, want: runtime.ErrorFull{}},
		{name: "failed", err: fault.Failed{Reason: "boom"}, want: runtime.ErrorFailed{Value: "boom"}},
		{name: "wrapped", err: errors.Join(errors.New("ctx"), fault.Invalid{Reason: "bad"}), want: runtime.ErrorInvalid{Value: "bad"}},
		{name: "anything else is failed with its text", err: errors.New("disk"), want: runtime.ErrorFailed{Value: "disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Failure = tt.err

			result, err := storagetest.NewStorage(memory).List(context.Background(), "")

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
