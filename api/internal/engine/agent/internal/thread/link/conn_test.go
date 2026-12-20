package link_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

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

func TestLiveConn(t *testing.T) {
	conn := link.NewConn[*fakeDriver, string](&fakeDriver{}, func() {}, func() {})
	assert.False(t, conn.Detached())
	assert.Empty(t, conn.LostReason())

	conn.Detach()
	conn.Lose("session refused")
	conn.Bind("claude", template.Values{Cwd: "/work"})

	assert.True(t, conn.Detached())
	assert.Equal(t, "session refused", conn.LostReason())
	assert.Equal(t, "claude", conn.Agent)
	assert.Equal(t, "/work", conn.Template.Cwd)
	select {
	case <-conn.Gone():
		t.Fatal("gone before the connection was dropped")
	default:
	}
}
