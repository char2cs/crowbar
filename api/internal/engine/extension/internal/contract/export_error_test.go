package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
		{name: "refused", wired: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}}, is: model.ErrRefused},
		{name: "needs approval", wired: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}}, is: model.ErrNeedsApproval},
		{name: "unavailable", wired: wittypes.ErrorUnavailable{Value: "busy"}, is: model.ErrUnavailable},
		{name: "invalid", wired: wittypes.ErrorInvalid{Value: "bad"}, is: model.ErrInvalid},
		{name: "not found", wired: wittypes.ErrorNotFound{Value: "thread"}, is: model.ErrNotFound},
		{name: "conflict", wired: wittypes.ErrorConflict{Value: 7}, is: model.ErrConflict},
		{name: "timeout", wired: wittypes.ErrorTimeout{}, is: model.ErrTimeout},
		{name: "cancelled", wired: wittypes.ErrorCancelled{}, is: model.ErrCancelled},
		{name: "failed", wired: wittypes.ErrorFailed{Value: "boom"}, is: model.ErrFailed},
		{name: "full", wired: wittypes.ErrorFull{}, is: model.ErrFull},
		{name: "unknown", wired: nil, is: model.ErrFailed},
		{name: "unknown denial", wired: wittypes.ErrorDenied{}, is: model.ErrFailed},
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
		denial model.Denial
	}{
		{
			name:   "refused reason",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}},
			denial: model.Refused{Reason: "loop"},
		},
		{
			name:   "needed grant",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}},
			denial: model.NeedsApproval{Grant: "process:git"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: failedServe(tt.wired)}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, model.ErrDenied)
			var denied model.Denied
			require.ErrorAs(t, err, &denied)
			require.Equal(t, tt.denial, denied.Denial)
		})
	}
}
