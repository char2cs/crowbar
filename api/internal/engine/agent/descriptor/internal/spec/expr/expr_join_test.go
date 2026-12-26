package expr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
)

func TestJoin_KeepsTheTrimmedPartsInOrder(t *testing.T) {
	branch := expr.Join(" item.type ", "item.tool")

	assert.Equal(t, []string{"item.type", "item.tool"}, branch.Parts())
	assert.Empty(t, branch.Source())
}
