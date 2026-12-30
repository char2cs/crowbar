package computer_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/computer"
)

func TestSystemNamesThisComputer(t *testing.T) {
	assert.NotContains(t, computer.System(context.Background()), ".local")
}

func TestSystemLocalIsANameInTheLocalNetworkOrNone(t *testing.T) {
	name := computer.SystemLocal(context.Background())

	assert.True(t, name == "" || strings.HasSuffix(name, ".local"), name)
}
