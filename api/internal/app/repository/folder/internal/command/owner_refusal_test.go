package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOwnerRefusal_EachRefusalCarriesItsCode(t *testing.T) {
	tests := []struct {
		err  error
		want problem.Code
	}{
		{command.ErrUserOwner, problem.Forbidden},
		{command.ErrPathOutside, problem.InvalidArgument},
		{command.ErrStale, problem.InvalidArgument},
		{command.ErrBusyWithoutOperation, problem.InvalidArgument},
		{command.ErrUnknownState, problem.InvalidArgument},
		{command.ErrLeaseHeld, problem.OperationRunning},
		{command.ErrRemovalRefused, problem.Forbidden},
		{command.ErrHoldsThreads, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
