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
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestImportsWireEveryFailureKind(t *testing.T) {
	denied := fmt.Errorf("fs: resolve: %w", model.ErrPathDenied)
	tooLarge := fmt.Errorf("fs: read: %w", model.ErrReadTooLarge)
	missing := fmt.Errorf("process: start: %w", model.ErrProgramNotFound)
	tests := []struct {
		name string
		err  error
		want wittypes.Error
	}{
		{name: "refused", err: model.Denied{Denial: model.Refused{Reason: "nope"}}, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "nope"}}},
		{name: "needs approval", err: needsApproval("fs:read"), want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "fs:read"}}},
		{name: "invalid", err: model.Invalid{Reason: "bad"}, want: wittypes.ErrorInvalid{Value: "bad"}},
		{name: "unavailable", err: model.Unavailable{Reason: "no keychain"}, want: wittypes.ErrorUnavailable{Value: "no keychain"}},
		{name: "not found", err: model.NotFound{What: "thing"}, want: wittypes.ErrorNotFound{Value: "thing"}},
		{name: "failed", err: model.Failed{Reason: "broke"}, want: wittypes.ErrorFailed{Value: "broke"}},
		{name: "cancelled", err: model.ErrCancelled, want: wittypes.ErrorCancelled{}},
		{name: "context cancelled", err: context.Canceled, want: wittypes.ErrorCancelled{}},
		{name: "timeout", err: model.ErrTimeout, want: wittypes.ErrorTimeout{}},
		{name: "deadline", err: context.DeadlineExceeded, want: wittypes.ErrorTimeout{}},
		{name: "full", err: model.ErrFull, want: wittypes.ErrorFull{}},
		{name: "forbidden broker error", err: denied, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: denied.Error()}}},
		{name: "too large broker error", err: tooLarge, want: wittypes.ErrorInvalid{Value: tooLarge.Error()}},
		{name: "missing broker program", err: missing, want: wittypes.ErrorNotFound{Value: missing.Error()}},
		{name: "anything else", err: errors.New("boom"), want: wittypes.ErrorFailed{Value: "boom"}},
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
