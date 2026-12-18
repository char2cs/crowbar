package extension_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestContinuations(t *testing.T) {
	const patient = time.Hour
	tests := []struct {
		name    string
		settle  func(r *rig, waitID string) error
		wantErr error
	}{
		{"completes a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Complete(demoID, waitID, []byte(`{}`))
		}, nil},
		{"fails a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Fail(demoID, waitID, "gave up")
		}, nil},
		{"refuses to complete another extension's call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Complete("other", waitID, []byte(`{}`))
		}, fault.ErrInvalid},
		{"refuses to fail an unknown call", func(
			r *rig,
			_ string,
		) error {
			return r.ext.Fail(demoID, "demo/w-999", "gave up")
		}, fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			waitID := r.ext.Pending(demoID, patient, []byte(`{}`), "review")

			require.ErrorIs(t, tt.settle(r, waitID), tt.wantErr)
		})
	}
}
