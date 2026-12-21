package desk_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestNewDesk_RolesShareTheHeldPrompts(t *testing.T) {
	d := newDeskWorld(t).desk

	d.Hold(port.AnswerPrompt{ChoiceID: "ask-1", ChatID: "t1", RunnerID: "r1"})
	d.ReleaseRunner("r1")

	assert.False(t, d.Holds("ask-1"))
}
