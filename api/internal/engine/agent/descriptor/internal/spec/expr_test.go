package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestExpr_Literal(t *testing.T) {
	testCases := []struct {
		name string
		expr spec.Expr
		want string
	}{
		{"first branch as written", spec.Paths("Allow once", "x"), "Allow once"},
		{"nothing", nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, testCase.expr.Literal())
		})
	}
}

func TestPaths_TrimsEachBranchAndKeepsTheOrder(t *testing.T) {
	paths := spec.Paths(" first ", "second")

	assert.Equal(t, spec.Expr{spec.Path("first"), spec.Path("second")}, paths)
	assert.Equal(t, "first", paths[0].Source())
	assert.Equal(t, "second", paths[1].Source())
}
