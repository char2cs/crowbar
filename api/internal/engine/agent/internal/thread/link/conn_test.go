package link_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/stretchr/testify/assert"
)

type fakeDriver struct {
	closed int
	err    error
}

func (d *fakeDriver) Close() error {
	d.closed++
	return d.err
}

func TestNewConnStartsAttachedAndFound(t *testing.T) {
	driver := &fakeDriver{}
	conn := link.NewConn[*fakeDriver, string](driver, func() {}, func() {})

	assert.Same(t, driver, conn.Driver)
	assert.False(t, conn.Detached())
	assert.Empty(t, conn.LostReason())
	select {
	case <-conn.Gone():
		t.Fatal("gone before the connection was retired")
	default:
	}
}
