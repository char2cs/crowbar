package witresult_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestImportsWireEveryFailureKind(t *testing.T) {
	denied := fmt.Errorf("fs: resolve: %w", rejection.ErrPathDenied)
	tooLarge := fmt.Errorf("fs: read: %w", argument.ErrReadTooLarge)
	missing := fmt.Errorf("process: start: %w", argument.ErrProgramNotFound)
	tests := []struct {
		name string
		err  error
		want wittypes.Error
	}{
		{name: "refused", err: verdict.Denied{Denial: verdict.Refuse("nope")}, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "nope"}}},
		{name: "needs approval", err: verdict.Denied{Denial: verdict.RequireApproval("git", "fs:read")}, want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "fs:read"}}},
		{name: "invalid", err: fault.Invalid{Reason: "bad"}, want: wittypes.ErrorInvalid{Value: "bad"}},
		{name: "unavailable", err: fault.Unavailable{Reason: "no keychain"}, want: wittypes.ErrorUnavailable{Value: "no keychain"}},
		{name: "not found", err: fault.NotFound{What: "thing"}, want: wittypes.ErrorNotFound{Value: "thing"}},
		{name: "failed", err: fault.Failed{Reason: "broke"}, want: wittypes.ErrorFailed{Value: "broke"}},
		{name: "cancelled", err: fault.ErrCancelled, want: wittypes.ErrorCancelled{}},
		{name: "context cancelled", err: context.Canceled, want: wittypes.ErrorCancelled{}},
		{name: "timeout", err: fault.ErrTimeout, want: wittypes.ErrorTimeout{}},
		{name: "deadline", err: context.DeadlineExceeded, want: wittypes.ErrorTimeout{}},
		{name: "full", err: ceiling.ErrFull, want: wittypes.ErrorFull{}},
		{name: "forbidden broker error", err: denied, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: denied.Error()}}},
		{name: "a missing approval stays a denial", err: problem.New(problem.NeedsApproval, "grant missing"), want: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "grant missing"}}},
		{name: "too large broker error", err: tooLarge, want: wittypes.ErrorInvalid{Value: tooLarge.Error()}},
		{name: "missing broker program", err: missing, want: wittypes.ErrorNotFound{Value: missing.Error()}},
		{name: "anything else", err: errors.New("boom"), want: wittypes.ErrorFailed{Value: "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := witresult.BrokerFailed[witabi.Unit](tt.err)

			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
