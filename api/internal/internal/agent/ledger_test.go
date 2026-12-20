package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"

	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAgentLedger_WiresEveryLedgerPort(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeAgent()).Layers
	var ports engineagent.Ports

	agentLedger(built, &ports)

	assert.NotNil(t, ports.Ledger)
	assert.NotNil(t, ports.LedgerReader)
	assert.NotNil(t, ports.LedgerFeed)
}
