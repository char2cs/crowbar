package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestDecoded_ReadsAKeyFromAnObjectOrFromJSONTextAtThePath(t *testing.T) {
	doc := map[string]any{
		"object": map[string]any{"inner": map[string]any{"text": "from object"}},
		"text":   `{"inner":{"text":"from json"}}`,
		"broken": `{"inner":`,
		"scalar": 7,
	}
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "an object at the path", path: "object", want: "from object"},
		{name: "JSON text at the path", path: "text", want: "from json"},
		{name: "text that is not JSON", path: "broken", want: ""},
		{name: "a value that is neither", path: "scalar", want: ""},
		{name: "a missing path", path: "absent", want: ""},
	}
	for _, tc := range cases {
		paths := descriptor.Expr{descriptor.Decoded(tc.path, "inner.text")}
		if got := mapping.String(doc, paths); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
