package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func failedServe(
	wired runtime.Error,
) []any {
	return []any{runtime.Result[string, runtime.Error]{Err: wired, Failed: true}}
}

func TestExportsMapGuestErrors(t *testing.T) {
	tests := []struct {
		name   string
		wired  runtime.Error
		is     error
		reason string
	}{
		{name: "refused", wired: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "loop"}}, is: model.ErrRefused},
		{name: "needs approval", wired: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "process:git"}}, is: model.ErrNeedsApproval},
		{name: "unavailable", wired: runtime.ErrorUnavailable{Value: "busy"}, is: model.ErrUnavailable},
		{name: "invalid", wired: runtime.ErrorInvalid{Value: "bad"}, is: model.ErrInvalid},
		{name: "not found", wired: runtime.ErrorNotFound{Value: "thread"}, is: model.ErrNotFound},
		{name: "conflict", wired: runtime.ErrorConflict{Value: 7}, is: model.ErrConflict},
		{name: "timeout", wired: runtime.ErrorTimeout{}, is: model.ErrTimeout},
		{name: "cancelled", wired: runtime.ErrorCancelled{}, is: model.ErrCancelled},
		{name: "failed", wired: runtime.ErrorFailed{Value: "boom"}, is: model.ErrFailed},
		{name: "full", wired: runtime.ErrorFull{}, is: model.ErrFull},
		{name: "unknown", wired: nil, is: model.ErrFailed},
		{name: "unknown denial", wired: runtime.ErrorDenied{}, is: model.ErrFailed},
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
		wired  runtime.Error
		denial model.Denial
	}{
		{
			name:   "refused reason",
			wired:  runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "loop"}},
			denial: model.Refused{Reason: "loop"},
		},
		{
			name:   "needed grant",
			wired:  runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "process:git"}},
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
