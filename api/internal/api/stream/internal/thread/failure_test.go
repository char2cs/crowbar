package thread

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFailureCarriesProblemCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code problem.Code
	}{
		{name: "errFeedFailed", err: errFeedFailed, code: problem.Internal},
		{name: "errGone", err: errGone, code: problem.NotFound},
		{name: "errUnreadable", err: errUnreadable, code: problem.Unavailable},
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
