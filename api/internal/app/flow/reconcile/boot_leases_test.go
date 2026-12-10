package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
)

type fakeLeaseLog struct {
	steps    []string
	sweepErr error
	lapseErr error
	reasons  []string
}

func (f *fakeLeaseLog) Sweep(
	context.Context,
) error {
	f.steps = append(f.steps, "sweep")
	return f.sweepErr
}

func (f *fakeLeaseLog) LapseAllHeld(
	_ context.Context,
	reason string,
) error {
	f.steps = append(f.steps, "lapse")
	f.reasons = append(f.reasons, reason)
	return f.lapseErr
}

func TestBootLeasesRun(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name       string
		log        *fakeLeaseLog
		wantErr    bool
		wantSteps  []string
		wantReason []string
	}{
		{
			name:       "orphans are swept before every lease lapses as Crowbar restarted",
			log:        &fakeLeaseLog{},
			wantSteps:  []string{"sweep", "lapse"},
			wantReason: []string{"Crowbar restarted"},
		},
		{
			name:      "a failed sweep leaves the leases held",
			log:       &fakeLeaseLog{sweepErr: boom},
			wantErr:   true,
			wantSteps: []string{"sweep"},
		},
		{
			name:       "a failed lapse is reported",
			log:        &fakeLeaseLog{lapseErr: boom},
			wantErr:    true,
			wantSteps:  []string{"sweep", "lapse"},
			wantReason: []string{"Crowbar restarted"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := reconcile.NewBootLeases(tc.log, tc.log).Run(t.Context())

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.wantSteps, tc.log.steps)
			assert.Equal(t, tc.wantReason, tc.log.reasons)
		})
	}
}

func TestBootLeasesRunIsRepeatable(t *testing.T) {
	log := &fakeLeaseLog{}
	leases := reconcile.NewBootLeases(log, log)

	assert.NoError(t, leases.Run(t.Context()))
	assert.NoError(t, leases.Run(t.Context()))
	assert.Equal(t, []string{"sweep", "lapse", "sweep", "lapse"}, log.steps)
}
