package tool_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestInputKey(t *testing.T) {
	assert.Equal(t, tool.InputKey([]byte(`{"a":1,"b":2}`)), tool.InputKey([]byte(`{ "a": 1, "b": 2 }`)), "whitespace is not part of the key")
	assert.NotEqual(t, tool.InputKey([]byte(`{"a":1}`)), tool.InputKey([]byte(`{"a":2}`)))
	assert.Equal(t, tool.InputKey([]byte("1.0")), tool.InputKey([]byte("1.0")))
	assert.NotEqual(t, tool.InputKey([]byte("1.0")), tool.InputKey([]byte("1")), "numbers keep their spelling")
	for _, bad := range []string{"", "{", `{"a":1} {"b":2}`} {
		assert.Empty(t, tool.InputKey([]byte(bad)), bad)
	}
}
