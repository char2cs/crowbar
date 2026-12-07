package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIgnoreRefusal_EachRefusalCarriesItsCode(t *testing.T) {
	tests := []struct {
		err  error
		want problem.Code
	}{
		{command.ErrFolderMissing, problem.NotFound},
		{command.ErrNotOwner, problem.Forbidden},
		{command.ErrIgnoreNeedsPath, problem.Forbidden},
		{command.ErrIgnoreTooManyList, problem.InvalidArgument},
		{command.ErrIgnoreTooLong, problem.InvalidArgument},
		{command.ErrIgnoreTooLarge, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
