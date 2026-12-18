package mapexpr_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const exprField = "field"

func decodeExpr(
	text string,
) (
	descriptor.Expr,
	error,
) {
	var fields descriptor.FieldMap
	if err := yaml.Unmarshal([]byte(exprField+": "+text), &fields); err != nil {
		return nil, err
	}
	return fields[exprField], nil
}

func exprOf(
	t *testing.T,
	text string,
) descriptor.Expr {
	t.Helper()
	expr, err := decodeExpr(text)
	require.NoError(t, err)
	return expr
}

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
		paths := exprOf(t, "{json: "+tc.path+", path: inner.text}")
		if got := mapfield.String(doc, paths); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
