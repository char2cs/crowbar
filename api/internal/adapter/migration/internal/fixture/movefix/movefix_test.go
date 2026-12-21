package movefix_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
)

func TestPlainMove_IsOneRequestedMove(t *testing.T) {
	rows := movefix.PlainMove(t, "f1")

	require.Len(t, rows, 1)
	assert.Equal(t, ledger.KindMove, rows[0].Kind)
}
