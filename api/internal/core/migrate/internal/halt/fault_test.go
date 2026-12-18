package halt

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func TestFault_ReadsAsTheHaltMessageAndUnwrapsToItsCause(t *testing.T) {
	cause := errors.New("cannot count rows")
	s := step.Step{Number: 2, Name: "b"}
	f := &Fault{PlanFailed, s, cause}

	assert.Equal(t, Message(PlanFailed, s, cause), f.Error())
	assert.ErrorIs(t, f, cause)
}
