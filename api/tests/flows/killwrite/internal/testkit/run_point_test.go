package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
)

func TestRunPoint(t *testing.T) {
	tests := []struct {
		name    string
		flags   []string
		wantErr error
	}{
		{name: "a daemon that honours the hook", flags: nil},
		{name: "a daemon that refuses an action", flags: []string{serving.BadTree}, wantErr: session.ErrStatus},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, testkit.RunPoint(t, point.NewThread, tc.flags...), tc.wantErr)
		})
	}
}
