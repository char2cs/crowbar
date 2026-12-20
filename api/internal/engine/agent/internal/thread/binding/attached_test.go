package binding_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
)

func TestLiveAttached(t *testing.T) {
	attached := binding.NewAttached[string]()
	_, ok := attached.Get("r1")
	assert.False(t, ok)
	_, ok = attached.TerminalSession("r1")
	assert.False(t, ok)

	view := binding.AttachedView[string]{
		TerminalSessionID: "term-1",
		Agent:             "claude",
		Template:          template.Values{Cwd: "/work"},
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
