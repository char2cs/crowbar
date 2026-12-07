package migrate

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFault_ReadsAsTheHaltMessageAndUnwrapsToItsCause(t *testing.T) {
	cause := errors.New("cannot count rows")
	step := Step{Number: 2, Name: "b"}
	f := &fault{HaltPlanFailed, step, cause}

	assert.Equal(t, haltMessage(HaltPlanFailed, step, cause), f.Error())
	assert.ErrorIs(t, f, cause)
}
