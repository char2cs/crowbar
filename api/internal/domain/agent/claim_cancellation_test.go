package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

func TestAgentClaimCancellation_TableName(t *testing.T) {
	assert.Equal(t, "agent_claim_cancellations", agent.ClaimCancellation{}.TableName())
}
