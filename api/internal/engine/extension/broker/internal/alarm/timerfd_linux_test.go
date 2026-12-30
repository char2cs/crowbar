package alarm

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestTimerfd_WaitReturnsForAPastMoment(t *testing.T) {
	kernel, err := open()
	require.NoError(t, err)
	defer func() { assert.NoError(t, kernel.Close()) }()

	require.NoError(t, kernel.Set(time.Now().Add(-time.Second)))

	require.NoError(t, kernel.Wait())
}

func TestTimerfd_CloseEndsTheWait(t *testing.T) {
	kernel, err := open()
	require.NoError(t, err)
	require.NoError(t, kernel.Set(time.Now().Add(time.Hour)))
	waited := make(chan error, 1)
	go func() { waited <- kernel.Wait() }()

	require.NoError(t, kernel.Close())

	require.ErrorIs(t, <-waited, os.ErrClosed)
}

func TestArmed_ReadsTheAnswerToSettingATimer(t *testing.T) {
	tests := []struct {
		name   string
		answer error
		want   error
	}{
		{"taken", nil, nil},
		{"taken, after a clock set nobody has read", unix.ECANCELED, errClockSet},
		{"refused", unix.EINVAL, unix.EINVAL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, armed(tt.answer), tt.want)
		})
	}
}

func TestTimerfd_SetAfterCloseFails(t *testing.T) {
	kernel, err := open()
	require.NoError(t, err)
	require.NoError(t, kernel.Close())

	require.Error(t, kernel.Set(time.Now()))
}
