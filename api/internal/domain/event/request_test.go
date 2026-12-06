package event_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestRequest_DecodesItsWireNames(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want event.Request
	}{
		{"sub with cursor", `{"op":"sub","scope":"chat:c1","since":42}`, event.Request{Op: event.OpSub, Scope: "chat:c1", Since: 42}},
		{"unsub", `{"op":"unsub","scope":"projects"}`, event.Request{Op: event.OpUnsub, Scope: "projects"}},
		{"window", `{"op":"sub","scope":"doc:/a.md","bytes":4096}`, event.Request{Op: event.OpSub, Scope: "doc:/a.md", Bytes: 4096}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got event.Request
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &got))
			assert.Equal(t, tc.want, got)
		})
	}
}
