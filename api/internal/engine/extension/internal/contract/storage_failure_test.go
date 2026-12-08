package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestStorageFailureMapsEveryKindOfError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want runtime.Error
	}{
		{name: "refused", err: model.Denied{Denial: model.Refused{Reason: "no"}}, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "no"}}},
		{name: "needs approval", err: model.Denied{Denial: model.NeedsApproval{Grant: "fs"}}, want: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "fs"}}},
		{name: "unavailable", err: model.Unavailable{Reason: "rate"}, want: runtime.ErrorUnavailable{Value: "rate"}},
		{name: "invalid", err: model.Invalid{Reason: "bad"}, want: runtime.ErrorInvalid{Value: "bad"}},
		{name: "not found", err: model.NotFound{What: "x"}, want: runtime.ErrorNotFound{Value: "x"}},
		{name: "conflict", err: model.Conflict{Revision: 3}, want: runtime.ErrorConflict{Value: 3}},
		{name: "timeout", err: model.ErrTimeout, want: runtime.ErrorTimeout{}},
		{name: "cancelled", err: model.ErrCancelled, want: runtime.ErrorCancelled{}},
		{name: "full", err: model.ErrFull, want: runtime.ErrorFull{}},
		{name: "failed", err: model.Failed{Reason: "boom"}, want: runtime.ErrorFailed{Value: "boom"}},
		{name: "wrapped", err: errors.Join(errors.New("ctx"), model.Invalid{Reason: "bad"}), want: runtime.ErrorInvalid{Value: "bad"}},
		{name: "anything else is failed with its text", err: errors.New("disk"), want: runtime.ErrorFailed{Value: "disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.failure = tt.err

			result, err := newStorage(memory).List(context.Background(), "")

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
