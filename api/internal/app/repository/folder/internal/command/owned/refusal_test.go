package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOwnerRefusal_EachRefusalCarriesItsCode(t *testing.T) {
	tests := []struct {
		err  error
		want problem.Code
	}{
		{owned.ErrUserOwner, problem.Forbidden},
		{owned.ErrPathOutside, problem.InvalidArgument},
		{owned.ErrStale, problem.InvalidArgument},
		{owned.ErrBusyWithoutOperation, problem.InvalidArgument},
		{owned.ErrUnknownState, problem.InvalidArgument},
		{owned.ErrLeaseHeld, problem.OperationRunning},
		{owned.ErrRemovalRefused, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
