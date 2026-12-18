package agent_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestPromptLosses_LosingAnAPISessionOfAnUnknownThreadDoesNotPanic(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	runner := session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}

	assert.NotPanics(t, func() {
		agent.NewPromptLosses(w.agent).LoseAPISession(t.Context(), "t1", runner, "s1", errors.New("lost"))
	})
}
