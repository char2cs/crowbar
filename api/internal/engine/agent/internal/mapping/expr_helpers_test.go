package mapping_test

import (
	"testing"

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
