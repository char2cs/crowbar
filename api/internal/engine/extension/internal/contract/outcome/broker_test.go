package outcome_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestImportsWireEveryFailureKind(t *testing.T) {
	denied := fmt.Errorf("fs: resolve: %w", rejection.ErrPathDenied)
	tooLarge := fmt.Errorf("fs: read: %w", rejection.ErrReadTooLarge)
	missing := fmt.Errorf("process: start: %w", rejection.ErrProgramNotFound)
	tests := []struct {
		name string
		err  error
		want runtime.Error
	}{
		{name: "refused", err: verdict.Denied{Denial: verdict.Refused{Reason: "nope"}}, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "nope"}}},
		{name: "needs approval", err: gatetest.NeedsApproval("fs:read"), want: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "fs:read"}}},
		{name: "invalid", err: fault.Invalid{Reason: "bad"}, want: runtime.ErrorInvalid{Value: "bad"}},
		{name: "unavailable", err: fault.Unavailable{Reason: "no keychain"}, want: runtime.ErrorUnavailable{Value: "no keychain"}},
		{name: "not found", err: fault.NotFound{What: "thing"}, want: runtime.ErrorNotFound{Value: "thing"}},
		{name: "failed", err: fault.Failed{Reason: "broke"}, want: runtime.ErrorFailed{Value: "broke"}},
		{name: "cancelled", err: fault.ErrCancelled, want: runtime.ErrorCancelled{}},
		{name: "context cancelled", err: context.Canceled, want: runtime.ErrorCancelled{}},
		{name: "timeout", err: ceiling.ErrTimeout, want: runtime.ErrorTimeout{}},
		{name: "deadline", err: context.DeadlineExceeded, want: runtime.ErrorTimeout{}},
		{name: "full", err: ceiling.ErrFull, want: runtime.ErrorFull{}},
		{name: "forbidden broker error", err: denied, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: denied.Error()}}},
		{name: "too large broker error", err: tooLarge, want: runtime.ErrorInvalid{Value: tooLarge.Error()}},
		{name: "missing broker program", err: missing, want: runtime.ErrorNotFound{Value: missing.Error()}},
		{name: "anything else", err: errors.New("boom"), want: runtime.ErrorFailed{Value: "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
			gate := h.Gate(gatetest.FailingGrants{Err: tt.err})
			files := filesystemhost.New(gate, h.Roots(), h.Broker)

			result, err := files.Stat(h.Ctx(), h.Space)

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
