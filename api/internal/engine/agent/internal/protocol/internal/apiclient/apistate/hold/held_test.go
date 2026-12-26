package hold_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/hold"

	"github.com/stretchr/testify/assert"
)

func TestWithdrawAndRestore_APlainValueIsPutBack(t *testing.T) {
	remembered := map[string]string{"f": "v"}
	literals := map[string]struct{}{}

	prior := hold.Withdraw(remembered, literals, map[string]string{"f": "path"})
	assert.Empty(t, remembered)
	hold.Restore(remembered, literals, "f", prior["f"])

	assert.Equal(t, map[string]string{"f": "v"}, remembered)
	assert.Empty(t, literals)
}

func TestWithdrawAndRestore_ALiteralValueIsPutBackAsALiteral(t *testing.T) {
	remembered := map[string]string{"f": "v"}
	literals := map[string]struct{}{"f": {}}

	prior := hold.Withdraw(remembered, literals, map[string]string{"f": "path"})
	assert.Empty(t, literals)
	hold.Restore(remembered, literals, "f", prior["f"])

	assert.Equal(t, map[string]struct{}{"f": {}}, literals)
}

func TestWithdraw_NothingToCaptureWithdrawsNothing(t *testing.T) {
	assert.Nil(t, hold.Withdraw(nil, nil, nil))
}

func TestRestoreIgnoresAnUnheldValue(t *testing.T) {
	remembered := map[string]string{}

	hold.Restore(remembered, map[string]struct{}{}, "f", apiframe.HeldValue{Value: "v"})

	assert.Empty(t, remembered)
}
