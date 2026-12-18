package attached_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
)

func TestLiveAttached(t *testing.T) {
	attached := threadattached.NewAttached[string]()
	_, ok := attached.Get("r1")
	assert.False(t, ok)
	_, ok = attached.TerminalSession("r1")
	assert.False(t, ok)

	view := threadattached.AttachedView[string]{
		TerminalSessionID: "term-1",
		Agent:             "claude",
		Template:          template.Ctx{Cwd: "/work"},
	}
	attached.Set("r1", view)

	got, ok := attached.Get("r1")
	assert.True(t, ok)
	assert.Equal(t, view, got)
	session, ok := attached.TerminalSession("r1")
	assert.True(t, ok)
	assert.Equal(t, "term-1", session)

	attached.Drop("r1")
	_, ok = attached.Get("r1")
	assert.False(t, ok)
}
