package expr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
)

func TestExpr_Literal(t *testing.T) {
	testCases := []struct {
		name string
		expr expr.Expr
		want string
	}{
		{"first branch as written", expr.Paths("Allow once", "x"), "Allow once"},
		{"nothing", nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, testCase.expr.Literal())
		})
	}
}

func TestPaths_TrimsEachBranchAndKeepsTheOrder(t *testing.T) {
	paths := expr.Paths(" first ", "second")

	assert.Equal(t, expr.Expr{expr.Path("first"), expr.Path("second")}, paths)
	assert.Equal(t, "first", paths[0].Source())
	assert.Equal(t, "second", paths[1].Source())
}
