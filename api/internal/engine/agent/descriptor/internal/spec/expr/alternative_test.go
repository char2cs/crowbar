package expr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
)

func TestPath_TrimsAndExposesOnlyItsSource(t *testing.T) {
	branch := expr.Path("  turn.text ")

	assert.Equal(t, "turn.text", branch.Source())
	assert.Nil(t, branch.Regexp())
	assert.Nil(t, branch.Parts())
	assert.Empty(t, branch.Inner())
}
