package fakerig_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
)

func TestRigOpenWiresTheSessionAndRecordsIt(t *testing.T) {
	tests := []struct {
		name          string
		shellless     bool
		engineless    bool
		wantShell     bool
		wantEngineClk bool
	}{
		{"full session", false, false, true, true},
		{"without shell", true, false, false, true},
		{"without engine clock", false, true, true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Shellless = tc.shellless
			r.Engineless = tc.engineless
			session, err := r.Open(context.Background(), playbook.Job(condition.VariantSteady, nil, nil))
			require.NoError(t, err)
			require.Equal(t, daemon.V1, session.Version)
			require.Equal(t, tc.wantShell, session.Shell.Keys != nil)
			require.Equal(t, tc.wantEngineClk, session.Engine != nil)
			require.NoError(t, session.Keep())
			require.NoError(t, session.Close(context.Background()))
			require.Equal(t, []string{"open", "keep", "close"}, r.Ops())
		})
	}
}

func TestRigOpenFailsWhenTheOpenOperationFails(t *testing.T) {
	errOpen := errors.New("open failed")
	r := fakerig.New()
	r.FailOn["open"] = errOpen
	_, err := r.Open(context.Background(), playbook.Job(condition.VariantSteady, nil, nil))
	require.ErrorIs(t, err, errOpen)
}

func TestRigInjectAndHealthRecordTheirOperations(t *testing.T) {
	r := fakerig.New()
	require.NoError(t, r.Inject(context.Background(), condition.Fault{Kind: "kill9", On: "x"}))
	require.NoError(t, r.WaitHealthy(context.Background()))
	require.Equal(t, []string{"inject:kill9:x", "healthy"}, r.Ops())
}
