package wire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestRequest_DecodesItsWireNames(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want wire.Request
	}{
		{"sub with cursor", `{"op":"sub","scope":"chat:c1","since":42}`, wire.Request{Op: wire.OpSub, Scope: "chat:c1", Since: 42}},
		{"unsub", `{"op":"unsub","scope":"projects"}`, wire.Request{Op: wire.OpUnsub, Scope: "projects"}},
		{"window", `{"op":"sub","scope":"doc:/a.md","bytes":4096}`, wire.Request{Op: wire.OpSub, Scope: "doc:/a.md", Bytes: 4096}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got wire.Request
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &got))
			assert.Equal(t, tc.want, got)
		})
	}
}
