package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestAllocRefusal_EachRefusalCarriesItsCode(t *testing.T) {
	tests := []struct {
		err  error
		want problem.Code
	}{
		{command.ErrHintInvalid, problem.InvalidArgument},
		{command.ErrAllocationScope, problem.InvalidArgument},
		{command.ErrAllocatedElsewhere, problem.Conflict},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
