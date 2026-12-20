package answer_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/assert"
)

func TestNewDesk_HoldsThePromptItIsGiven(t *testing.T) {
	desk := answer.NewDesk(newLedger(), answer.Clock{Now: time.Now, After: time.After})
	assert.False(t, desk.Holds(choiceOne))

	desk.Hold(port.AnswerPrompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})

	assert.True(t, desk.Holds(choiceOne))
}
