package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func failedServe(
	wired wittypes.Error,
) []any {
	return []any{witabi.Result[string, wittypes.Error]{Err: wired, Failed: true}}
}

func TestExportsMapGuestErrors(t *testing.T) {
	tests := []struct {
		name   string
		wired  wittypes.Error
		is     error
		reason string
	}{
		{name: "refused", wired: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}}, is: verdict.ErrRefused},
		{name: "needs approval", wired: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}}, is: verdict.ErrNeedsApproval},
		{name: "unavailable", wired: wittypes.ErrorUnavailable{Value: "busy"}, is: fault.ErrUnavailable},
		{name: "invalid", wired: wittypes.ErrorInvalid{Value: "bad"}, is: fault.ErrInvalid},
		{name: "not found", wired: wittypes.ErrorNotFound{Value: "thread"}, is: fault.ErrNotFound},
		{name: "conflict", wired: wittypes.ErrorConflict{Value: 7}, is: storageop.ErrConflict},
		{name: "timeout", wired: wittypes.ErrorTimeout{}, is: fault.ErrTimeout},
		{name: "cancelled", wired: wittypes.ErrorCancelled{}, is: fault.ErrCancelled},
		{name: "failed", wired: wittypes.ErrorFailed{Value: "boom"}, is: fault.ErrFailed},
		{name: "full", wired: wittypes.ErrorFull{}, is: ceiling.ErrFull},
		{name: "unknown", wired: nil, is: fault.ErrFailed},
		{name: "unknown denial", wired: wittypes.ErrorDenied{}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: failedServe(tt.wired)}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, tt.is)
		})
	}
}

func TestExportsKeepTheDenialDetail(t *testing.T) {
	tests := []struct {
		name   string
		wired  wittypes.Error
		denial verdict.Denial
	}{
		{
			name:   "refused reason",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}},
			denial: verdict.Refused{Reason: "loop"},
		},
		{
			name:   "needed grant",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}},
			denial: verdict.NeedsApproval{Grant: "process:git"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: failedServe(tt.wired)}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, verdict.ErrDenied)
			var denied verdict.Denied
			require.ErrorAs(t, err, &denied)
			require.Equal(t, tt.denial, denied.Denial)
		})
	}
}
