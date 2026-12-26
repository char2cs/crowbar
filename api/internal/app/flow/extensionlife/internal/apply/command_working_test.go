package apply_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
)

func TestCommandWorking(t *testing.T) {
	assert.False(t, apply.CommandWorking(apply.Never).IsWorking("thread-1"))
}
