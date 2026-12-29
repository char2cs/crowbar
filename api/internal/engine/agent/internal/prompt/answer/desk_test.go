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

	desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})

	_, waiting := desk.Pending(choiceOne, threadID)
	assert.True(t, waiting)
}
