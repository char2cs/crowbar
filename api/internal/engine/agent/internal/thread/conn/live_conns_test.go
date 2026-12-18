package conn_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	threadconn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/conn"
)

type connProbe struct {
	driver   *fakeDriver
	canceled int
	killed   int
	conn     *threadconn.Conn[*fakeDriver, string]
}

func newConnProbe(
	closeErr error,
) (
	probe *connProbe,
) {
	probe = &connProbe{driver: &fakeDriver{err: closeErr}}
	probe.conn = threadconn.NewConn[*fakeDriver, string](
		probe.driver,
		func() { probe.canceled++ },
		func() { probe.killed++ },
	)
	return probe
}

func TestLiveConnsDrop(t *testing.T) {
	tests := []struct {
		name     string
		closeErr error
	}{
		{"clean close", nil},
		{"close error is tolerated", errors.New("broken pipe")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := threadconn.NewConns[*fakeDriver, string]()
			probe := newConnProbe(tc.closeErr)
			conns.Set("r1", probe.conn)

			got, ok := conns.Get("r1")
			assert.True(t, ok)
			assert.Same(t, probe.conn, got)

			conns.Drop("r1")
			conns.Drop("r1")
			_, ok = conns.Get("r1")
			assert.False(t, ok)
			assert.Equal(t, 1, probe.canceled)
			assert.Equal(t, 1, probe.driver.closed)
			assert.Equal(t, 1, probe.killed)
			<-probe.conn.Gone()
		})
	}
}

func TestLiveConnsCloseAllDetaches(t *testing.T) {
	conns := threadconn.NewConns[*fakeDriver, string]()
	first, second := newConnProbe(nil), newConnProbe(nil)
	conns.Set("r1", first.conn)
	conns.Set("r2", second.conn)

	conns.CloseAll()

	for _, probe := range []*connProbe{first, second} {
		assert.True(t, probe.conn.Detached())
		assert.Equal(t, 1, probe.driver.closed)
	}
	_, ok := conns.Get("r1")
	assert.False(t, ok)
}
