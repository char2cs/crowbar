package alarm

import (
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errBroken  = errors.New("broken")
	errRefused = errors.New("refused")
)

type fakeKernel struct {
	wakes   chan error
	set     []time.Time
	refusal error
}

func newFakeKernel() *fakeKernel {
	return &fakeKernel{wakes: make(chan error, 1)}
}

func (k *fakeKernel) Set(at time.Time) error {
	k.set = append(k.set, at)
	return k.refusal
}

func (k *fakeKernel) Wait() error {
	return <-k.wakes
}

func (k *fakeKernel) Close() error {
	k.wakes <- os.ErrClosed
	return nil
}

func running(
	t *testing.T,
	kernel *fakeKernel,
) *kernelTimer {
	t.Helper()
	timer := newKernelTimer(kernel)
	t.Cleanup(func() { assert.NoError(t, timer.Close()) })
	return timer
}

func TestKernelTimer_Arm_KeepsTheMomentWithinWhatAKernelCounts(t *testing.T) {
	noon := time.Date(2030, time.May, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		at   time.Time
		want time.Time
	}{
		{"an ordinary moment", noon, noon},
		{"the zero time", time.Time{}, time.Unix(0, 1)},
		{"the start of the epoch, which would disarm", time.Unix(0, 0), time.Unix(0, 1)},
		{"far beyond nanoseconds", time.Date(9999, time.January, 1, 0, 0, 0, 0, time.UTC), time.Unix(0, math.MaxInt64)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kernel := newFakeKernel()
			timer := running(t, kernel)

			require.NoError(t, timer.Arm(tt.at))

			require.Len(t, kernel.set, 1)
			assert.True(t, tt.want.Equal(kernel.set[0]), kernel.set[0])
		})
	}
}

func TestKernelTimer_Fired_WakesEveryTimeTheKernelDoes(t *testing.T) {
	kernel := newFakeKernel()
	timer := running(t, kernel)

	for range 3 {
		kernel.wakes <- nil

		<-timer.Fired()
	}
}

func TestKernelTimer_AKernelThatFailsWakesTheOwnerAndRefusesToArm(t *testing.T) {
	kernel := newFakeKernel()
	timer := newKernelTimer(kernel)

	kernel.wakes <- errBroken
	<-timer.Fired()
	<-timer.ended

	require.ErrorIs(t, timer.Arm(time.Now()), errBroken)
}

func TestKernelTimer_Arm_PassesOnARefusal(t *testing.T) {
	kernel := newFakeKernel()
	kernel.refusal = errRefused
	timer := running(t, kernel)

	require.ErrorIs(t, timer.Arm(time.Now()), errRefused)
}

func TestKernelTimer_Arm_AClockSetNobodyHasHeardOfWakesTheOwner(t *testing.T) {
	kernel := newFakeKernel()
	kernel.refusal = fmt.Errorf("set: %w", errClockSet)
	timer := running(t, kernel)

	require.NoError(t, timer.Arm(time.Now()))

	<-timer.Fired()
}

func TestKernelTimer_Close(t *testing.T) {
	kernel := newFakeKernel()
	timer := newKernelTimer(kernel)

	require.NoError(t, timer.Close())

	t.Run("refuses to arm afterwards", func(t *testing.T) {
		require.ErrorIs(t, timer.Arm(time.Now()), os.ErrClosed)
		assert.Empty(t, kernel.set)
	})
	t.Run("does not wake the owner", func(t *testing.T) {
		assert.Empty(t, timer.Fired())
	})
	t.Run("may be called again", func(t *testing.T) {
		require.NoError(t, timer.Close())
	})
}
