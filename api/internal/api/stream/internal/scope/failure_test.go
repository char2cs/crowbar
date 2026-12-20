package scope_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFailureCarriesProblemCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code problem.Code
	}{
		{name: "ErrUnknown", err: scope.ErrUnknown, code: problem.InvalidArgument},
		{name: "ErrNoKey", err: scope.ErrNoKey, code: problem.InvalidArgument},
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
