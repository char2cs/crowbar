package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"

	"github.com/stretchr/testify/assert"
)

func TestMemorySessionLifecycle(t *testing.T) {
	mem := apistate.NewMemory()
	_, already := mem.Established(nil)
	assert.False(t, already)

	mem.RecordBirth(map[string]string{"cwd": "/w"})
	mem.RecordBirth(map[string]string{"cwd": "/ignored"})
	mem.MarkEstablished("")
	_, already = mem.Established(nil)
	assert.False(t, already)

	mem.MarkEstablished("s-1")
	out, already := mem.Established(map[string]string{"cwd": ""})
	assert.True(t, already)
	assert.Equal(t, "s-1", out[apistate.SessionKey])
	assert.Equal(t, "s-1", mem.SessionID())

	reopened := mem.Reopen(map[string]string{"extra": "x"})
	assert.Equal(t, map[string]string{"cwd": "/w", "extra": "x"}, reopened)
	assert.Empty(t, mem.SessionID())
	_, already = mem.Established(nil)
	assert.False(t, already)
}
