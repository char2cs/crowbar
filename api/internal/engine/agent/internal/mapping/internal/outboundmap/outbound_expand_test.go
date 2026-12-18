package outboundmap_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandTree(t *testing.T) {
	values := map[string]string{"n": "7", "empty": "", "s": "text"}
	literals := outboundmap.OutboundLiterals{"n": {}, "empty": {}}
	tests := []struct {
		name string
		node any
		want string
	}{
		{name: "whole literal placeholder keeps its JSON", node: "{n}", want: `7`},
		{name: "whole non-literal placeholder is text", node: "{s}", want: `"text"`},
		{name: "literal with empty value falls back to text", node: "{empty}", want: `""`},
		{name: "embedded placeholder is text", node: "g{n}", want: `"g7"`},
		{name: "nested objects and lists expand", node: map[string]any{"a": []any{"{n}", "{s}"}}, want: `{"a":[7,"text"]}`},
		{name: "other scalars pass through", node: 3, want: `3`},
		{name: "nil passes through", node: nil, want: `null`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := json.Marshal(outboundmap.ExpandTree(test.node, values, literals))

			require.NoError(t, err)
			assert.JSONEq(t, test.want, string(got))
		})
	}
}
