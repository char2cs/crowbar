package threadcorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
)

func TestPlainMove_IsOneRequestedMove(t *testing.T) {
	rows := threadcorpus.PlainMove(t, "f1")

	require.Len(t, rows, 1)
	assert.Equal(t, ledgerrow.KindMove, rows[0].Kind)
}
