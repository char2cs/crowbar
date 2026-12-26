package link_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnDetachAndLose(t *testing.T) {
	conn := link.NewConn[*fakeDriver, string](&fakeDriver{}, func() {}, func() {})

	conn.Detach()
	conn.Lose("session refused")

	assert.True(t, conn.Detached())
	assert.Equal(t, "session refused", conn.LostReason())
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
			retireAndCheck(t, tc.closeErr)
		})
	}
}

func retireAndCheck(
	t *testing.T,
	closeErr error,
) {
	t.Helper()
	driver := &fakeDriver{err: closeErr}
	canceled, killed := 0, 0
	conn := link.NewConn[*fakeDriver, string](
		driver,
		func() { canceled++ },
		func() { killed++ },
	)

	err := conn.Retire()

	require.ErrorIs(t, err, closeErr)
	assert.Equal(t, 1, canceled)
	assert.Equal(t, 1, driver.closed)
	assert.Equal(t, 1, killed)
	<-conn.Gone()
}
