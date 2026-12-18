package ignore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIgnoreRefusal_EachRefusalCarriesItsCode(t *testing.T) {
	tests := []struct {
		err  error
		want problem.Code
	}{
		{owned.ErrFolderMissing, problem.NotFound},
		{owned.ErrNotOwner, problem.Forbidden},
		{ignore.ErrIgnoreNeedsPath, problem.Forbidden},
		{ignore.ErrIgnoreTooManyList, problem.InvalidArgument},
		{ignore.ErrIgnoreTooLong, problem.InvalidArgument},
		{ignore.ErrIgnoreTooLarge, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
