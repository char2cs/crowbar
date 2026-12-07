package adapter_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
)

func TestLedger_RunsOnTheAgentsFileWithTheInjectedClock(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	c := openAt(t, t.TempDir(), adapter.WithClock(func() time.Time { return at }))

	require.NotNil(t, c.Ledger())
	assert.NotNil(t, c.Store(adapter.Agents))
}
