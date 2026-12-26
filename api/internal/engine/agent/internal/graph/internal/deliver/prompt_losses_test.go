package deliver_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type lostSessions struct {
	runnerdep.Losses
	sessions []string
}

func (l *lostSessions) LoseAPI(
	_ context.Context,
	threadID string,
	runner model.Runner,
	sessionID string,
	cause error,
) {
	l.sessions = append(l.sessions, threadID+" "+runner.ID+" "+sessionID+" "+cause.Error())
}

func TestPromptLosses_LosingAnAPISessionOfAnUnknownThreadDoesNotPanic(t *testing.T) {
	losses := &lostSessions{}

	deliver.NewPromptLosses(losses).LoseAPISession(t.Context(), "t1", model.Runner{ID: "r1"}, "s1", errors.New("lost"))

	assert.Equal(t, []string{"t1 r1 s1 lost"}, losses.sessions)
}
