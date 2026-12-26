package port_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
)

func TestSystemPacer(t *testing.T) {
	tests := []struct {
		name    string
		context func() context.Context
		ms      int
		wantErr error
	}{
		{name: "no wait", context: context.Background, ms: 0},
		{name: "canceled during a long wait", context: canceledContext, ms: int(time.Hour / time.Millisecond), wantErr: context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, port.SystemPacer(tc.context(), tc.ms), tc.wantErr)
		})
	}
}

func canceledContext() (
	ctx context.Context,
) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
