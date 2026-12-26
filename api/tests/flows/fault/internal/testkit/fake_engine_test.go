package testkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
)

func TestFakeEngine(t *testing.T) {
	tests := []struct {
		name        string
		engine      *testkit.FakeEngine
		wantHealthy error
		wantStop    error
	}{
		{name: "healthy", engine: &testkit.FakeEngine{Pid: 7}},
		{name: "failing", engine: &testkit.FakeEngine{Pid: 8, HealthErr: testkit.ErrBoom, StopErr: testkit.ErrBoom}, wantHealthy: testkit.ErrBoom, wantStop: testkit.ErrBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			tc.engine.Journal = &journal

			require.Equal(t, tc.engine.Pid, tc.engine.PID())
			require.Equal(t, tc.wantHealthy, tc.engine.WaitHealthy(context.Background()))
			require.Equal(t, tc.wantStop, tc.engine.Stop(context.Background()))
			require.Equal(t, []string{"healthy", "stop"}, journal)
		})
	}
}
