package conn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	threadconn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/conn"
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
	conn := threadconn.NewConn[*fakeDriver, string](&fakeDriver{}, func() {}, func() {})
	assert.False(t, conn.Detached())
	assert.Empty(t, conn.LostReason())

	conn.Detach()
	conn.Lose("session refused")
	conn.Bind("claude", template.Ctx{Cwd: "/work"})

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
