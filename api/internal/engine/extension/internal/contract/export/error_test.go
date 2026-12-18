package export_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
		{name: "refused", wired: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "loop"}}, is: verdict.ErrRefused},
		{name: "needs approval", wired: runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "process:git"}}, is: verdict.ErrNeedsApproval},
		{name: "unavailable", wired: runtime.ErrorUnavailable{Value: "busy"}, is: fault.ErrUnavailable},
		{name: "invalid", wired: runtime.ErrorInvalid{Value: "bad"}, is: fault.ErrInvalid},
		{name: "not found", wired: runtime.ErrorNotFound{Value: "thread"}, is: fault.ErrNotFound},
		{name: "conflict", wired: runtime.ErrorConflict{Value: 7}, is: fault.ErrConflict},
		{name: "timeout", wired: runtime.ErrorTimeout{}, is: ceiling.ErrTimeout},
		{name: "cancelled", wired: runtime.ErrorCancelled{}, is: fault.ErrCancelled},
		{name: "failed", wired: runtime.ErrorFailed{Value: "boom"}, is: fault.ErrFailed},
		{name: "full", wired: runtime.ErrorFull{}, is: ceiling.ErrFull},
		{name: "unknown", wired: nil, is: fault.ErrFailed},
		{name: "unknown denial", wired: runtime.ErrorDenied{}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: failedServe(tt.wired)}

			_, err := exporttest.NewExports(instance).Serve(context.Background(), "iface", "fn", "{}", exporttest.UserContext(t))

			require.ErrorIs(t, err, tt.is)
		})
	}
}

func TestExportsKeepTheDenialDetail(t *testing.T) {
	tests := []struct {
		name   string
		wired  runtime.Error
		denial verdict.Denial
	}{
		{
			name:   "refused reason",
			wired:  runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "loop"}},
			denial: verdict.Refused{Reason: "loop"},
		},
		{
			name:   "needed grant",
			wired:  runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "process:git"}},
			denial: verdict.NeedsApproval{Grant: "process:git"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: failedServe(tt.wired)}

			_, err := exporttest.NewExports(instance).Serve(context.Background(), "iface", "fn", "{}", exporttest.UserContext(t))

			require.ErrorIs(t, err, verdict.ErrDenied)
			var denied verdict.Denied
			require.ErrorAs(t, err, &denied)
			require.Equal(t, tt.denial, denied.Denial)
		})
	}
}
