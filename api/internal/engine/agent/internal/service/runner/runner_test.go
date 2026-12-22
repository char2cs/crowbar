package runner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_TheBuiltServiceAnswersFromItsDesk(t *testing.T) {
	assert.True(t, newRunners(heldDesk()).Holds("ask-1"))
}
