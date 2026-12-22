package pointer_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser/pointer"
)

func TestDecodeItem(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "name wins over text", raw: `{"tag":"a","name":"Home","text":"ignored"}`, want: `a "Home"`},
		{name: "text when no name", raw: `{"tag":"p","text":"body"}`, want: `p "body"`},
		{name: "tag only", raw: `{"tag":"div"}`, want: "div"},
		{name: "unreadable", raw: `"x"`, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, pointer.DecodeItem(json.RawMessage(tc.raw)).Label())
		})
	}
}
