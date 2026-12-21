package link_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDriver struct {
	closed int
	err    error
}

func (d *fakeDriver) Close() error {
	d.closed++
	return d.err
}

func TestConnTracksDetachAndLoss(t *testing.T) {
	conn := link.NewConn[*fakeDriver, string](&fakeDriver{}, func() {}, func() {})
	assert.False(t, conn.Detached())
	assert.Empty(t, conn.LostReason())

	conn.Detach()
	conn.Lose("session refused")

	assert.True(t, conn.Detached())
	assert.Equal(t, "session refused", conn.LostReason())
	select {
	case <-conn.Gone():
		t.Fatal("gone before the connection was retired")
	default:
	}
}

func TestConnRetire(t *testing.T) {
	tests := []struct {
		name     string
		closeErr error
	}{
		{"clean close", nil},
		{"close error is returned", errors.New("broken pipe")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &fakeDriver{err: tc.closeErr}
			canceled, killed := 0, 0
			conn := link.NewConn[*fakeDriver, string](
				driver,
				func() { canceled++ },
				func() { killed++ },
			)

			err := conn.Retire()

			require.ErrorIs(t, err, tc.closeErr)
			assert.Equal(t, 1, canceled)
			assert.Equal(t, 1, driver.closed)
			assert.Equal(t, 1, killed)
			<-conn.Gone()
		})
	}
}
