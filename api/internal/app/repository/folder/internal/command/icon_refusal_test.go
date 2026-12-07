package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIconRefusal_AnEmptyImageIsInvalid(t *testing.T) {
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(command.ErrEmptyImage))
}
