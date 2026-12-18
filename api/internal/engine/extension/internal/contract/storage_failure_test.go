package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestStorageFailureMapsEveryKindOfError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want wit.Error
	}{
		{name: "refused", err: model.Denied{Denial: model.Refused{Reason: "no"}}, want: wit.ErrorDenied{Value: wit.DenialRefused{Value: "no"}}},
		{name: "needs approval", err: model.Denied{Denial: model.NeedsApproval{Grant: "fs"}}, want: wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: "fs"}}},
		{name: "unavailable", err: model.Unavailable{Reason: "rate"}, want: wit.ErrorUnavailable{Value: "rate"}},
		{name: "invalid", err: model.Invalid{Reason: "bad"}, want: wit.ErrorInvalid{Value: "bad"}},
		{name: "not found", err: model.NotFound{What: "x"}, want: wit.ErrorNotFound{Value: "x"}},
		{name: "conflict", err: model.Conflict{Revision: 3}, want: wit.ErrorConflict{Value: 3}},
		{name: "timeout", err: model.ErrTimeout, want: wit.ErrorTimeout{}},
		{name: "cancelled", err: model.ErrCancelled, want: wit.ErrorCancelled{}},
		{name: "full", err: model.ErrFull, want: wit.ErrorFull{}},
		{name: "failed", err: model.Failed{Reason: "boom"}, want: wit.ErrorFailed{Value: "boom"}},
		{name: "wrapped", err: errors.Join(errors.New("ctx"), model.Invalid{Reason: "bad"}), want: wit.ErrorInvalid{Value: "bad"}},
		{name: "anything else is failed with its text", err: errors.New("disk"), want: wit.ErrorFailed{Value: "disk"}},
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
