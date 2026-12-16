package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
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

func TestPath_ReadsTheTrimmedDottedPath(t *testing.T) {
	doc := map[string]any{"turn": map[string]any{"text": "hello"}}
	if got := mapping.String(doc, descriptor.Paths("  turn.text ")); got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
}
