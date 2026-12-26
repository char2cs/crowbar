package registry_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/stretchr/testify/assert"
)

type fakeConn struct {
	detached int
	retired  int
	err      error
}

func (c *fakeConn) Detach() {
	c.detached++
}

func (c *fakeConn) Retire() error {
	c.retired++
	return c.err
}

func TestConnsDrop(t *testing.T) {
	tests := []struct {
		name     string
		closeErr error
	}{
		{"clean close", nil},
		{"close error is tolerated", errors.New("broken pipe")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := registry.NewConns[*fakeConn]()
			conn := &fakeConn{err: tc.closeErr}
			conns.Set("r1", conn)

			got, ok := conns.Get("r1")
			assert.True(t, ok)
			assert.Same(t, conn, got)

			conns.Drop("r1")
			conns.Drop("r1")
			_, ok = conns.Get("r1")
			assert.False(t, ok)
			assert.Equal(t, 1, conn.retired)
		})
	}
}

func TestConnsCloseAllDetaches(t *testing.T) {
	conns := registry.NewConns[*fakeConn]()
	first, second := &fakeConn{}, &fakeConn{}
	conns.Set("r1", first)
	conns.Set("r2", second)

	conns.CloseAll()

	for _, conn := range []*fakeConn{first, second} {
		assert.Equal(t, 1, conn.detached)
		assert.Equal(t, 1, conn.retired)
	}
	_, ok := conns.Get("r1")
	assert.False(t, ok)
}
