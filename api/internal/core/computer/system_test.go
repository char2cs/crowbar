package computer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/computer"
)

func TestSystemNamesThisComputer(t *testing.T) {
	assert.NotContains(t, computer.System(context.Background()), ".local")
}
