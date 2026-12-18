package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func failedServe(
	wired wit.Error,
) []any {
	return []any{wit.Result[string, wit.Error]{Err: wired, Failed: true}}
}

func TestExportsMapGuestErrors(t *testing.T) {
	tests := []struct {
		name   string
		wired  wit.Error
		is     error
		reason string
	}{
		{name: "refused", wired: wit.ErrorDenied{Value: wit.DenialRefused{Value: "loop"}}, is: model.ErrRefused},
		{name: "needs approval", wired: wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: "process:git"}}, is: model.ErrNeedsApproval},
		{name: "unavailable", wired: wit.ErrorUnavailable{Value: "busy"}, is: model.ErrUnavailable},
		{name: "invalid", wired: wit.ErrorInvalid{Value: "bad"}, is: model.ErrInvalid},
		{name: "not found", wired: wit.ErrorNotFound{Value: "thread"}, is: model.ErrNotFound},
		{name: "conflict", wired: wit.ErrorConflict{Value: 7}, is: model.ErrConflict},
		{name: "timeout", wired: wit.ErrorTimeout{}, is: model.ErrTimeout},
		{name: "cancelled", wired: wit.ErrorCancelled{}, is: model.ErrCancelled},
		{name: "failed", wired: wit.ErrorFailed{Value: "boom"}, is: model.ErrFailed},
		{name: "full", wired: wit.ErrorFull{}, is: model.ErrFull},
		{name: "unknown", wired: nil, is: model.ErrFailed},
		{name: "unknown denial", wired: wit.ErrorDenied{}, is: model.ErrFailed},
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
		wired  wit.Error
		denial model.Denial
	}{
		{
			name:   "refused reason",
			wired:  wit.ErrorDenied{Value: wit.DenialRefused{Value: "loop"}},
			denial: model.Refused{Reason: "loop"},
		},
		{
			name:   "needed grant",
			wired:  wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: "process:git"}},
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
