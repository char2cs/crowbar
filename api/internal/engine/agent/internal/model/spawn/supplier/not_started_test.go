package supplier_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

func TestNotStartedSaysOneSentenceAndKeepsTheCauseForTheLog(t *testing.T) {
	cause := errors.New("tty: pty start: fork/exec /bin/x: exec format error")
	err := supplier.NewNotStarted(problem.AgentNotStarted, "The agent could not run.", cause)
	wrapped := fmt.Errorf("prompt: send: replacement spawn: %w", err)

	assert.Equal(t, problem.Problem{Code: problem.AgentNotStarted, Message: "The agent could not run."}, problem.Of(wrapped))
	require.ErrorContains(t, wrapped, cause.Error())
}
