package attachment_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFailureCarriesProblemCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code problem.Code
	}{
		{name: "ErrIDRequired", err: attachment.ErrIDRequired, code: problem.InvalidArgument},
		{name: "ErrFileFieldRequired", err: attachment.ErrFileFieldRequired, code: problem.InvalidArgument},
		{name: "ErrPathAndIDRequired", err: attachment.ErrPathAndIDRequired, code: problem.InvalidArgument},
		{name: "ErrUnreadable", err: attachment.ErrUnreadable, code: problem.InvalidArgument},
		{name: "ErrIsDirectory", err: attachment.ErrIsDirectory, code: problem.InvalidArgument},
		{name: "ErrTooLarge", err: attachment.ErrTooLarge, code: problem.TooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotEmpty(t, tc.err.Error())
			var carried *problem.Error
			require.True(t, errors.As(tc.err, &carried))
			assert.Equal(t, tc.code, carried.Code)
		})
	}
}
