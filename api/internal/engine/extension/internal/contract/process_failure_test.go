package contract_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestImportsWireEveryFailureKind(t *testing.T) {
	denied := fmt.Errorf("fs: resolve: %w", model.ErrPathDenied)
	tooLarge := fmt.Errorf("fs: read: %w", model.ErrReadTooLarge)
	missing := fmt.Errorf("process: start: %w", model.ErrProgramNotFound)
	tests := []struct {
		name string
		err  error
		want wit.Error
	}{
		{name: "refused", err: model.Denied{Denial: model.Refused{Reason: "nope"}}, want: wit.ErrorDenied{Value: wit.DenialRefused{Value: "nope"}}},
		{name: "needs approval", err: needsApproval("fs:read"), want: wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: "fs:read"}}},
		{name: "invalid", err: model.Invalid{Reason: "bad"}, want: wit.ErrorInvalid{Value: "bad"}},
		{name: "unavailable", err: model.Unavailable{Reason: "no keychain"}, want: wit.ErrorUnavailable{Value: "no keychain"}},
		{name: "not found", err: model.NotFound{What: "thing"}, want: wit.ErrorNotFound{Value: "thing"}},
		{name: "failed", err: model.Failed{Reason: "broke"}, want: wit.ErrorFailed{Value: "broke"}},
		{name: "cancelled", err: model.ErrCancelled, want: wit.ErrorCancelled{}},
		{name: "context cancelled", err: context.Canceled, want: wit.ErrorCancelled{}},
		{name: "timeout", err: model.ErrTimeout, want: wit.ErrorTimeout{}},
		{name: "deadline", err: context.DeadlineExceeded, want: wit.ErrorTimeout{}},
		{name: "full", err: model.ErrFull, want: wit.ErrorFull{}},
		{name: "forbidden broker error", err: denied, want: wit.ErrorDenied{Value: wit.DenialRefused{Value: denied.Error()}}},
		{name: "too large broker error", err: tooLarge, want: wit.ErrorInvalid{Value: tooLarge.Error()}},
		{name: "missing broker program", err: missing, want: wit.ErrorNotFound{Value: missing.Error()}},
		{name: "anything else", err: errors.New("boom"), want: wit.ErrorFailed{Value: "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient, memoryVault{})
			gate := h.gate(failingGrants{err: tt.err})
			files := contract.NewFsimport(gate, h.roots(), h.broker)

			result, err := files.Stat(h.ctx(), h.space)

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
