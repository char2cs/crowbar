package answer_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"

	"github.com/stretchr/testify/assert"

	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

func TestNewDesk_HoldsThePromptItIsGiven(t *testing.T) {
	desk := answer.NewDesk(newLedger(), time.Now, time.After)
	assert.False(t, desk.Holds(choiceOne))

	desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})

	assert.True(t, desk.Holds(choiceOne))
}
