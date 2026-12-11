package problem_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSentinels_CarryTheirCodeAndMessage(t *testing.T) {
	tests := []struct {
		err     *problem.Error
		code    problem.Code
		message string
	}{
		{problem.ErrNotFound, problem.NotFound, "not found"},
		{problem.ErrUnauthorized, problem.Unauthorized, "unauthorized"},
		{problem.ErrInvalidArgument, problem.InvalidArgument, "invalid argument"},
		{problem.ErrConflict, problem.Conflict, "conflict"},
	}
	for _, tc := range tests {
		t.Run(tc.message, func(t *testing.T) {
			assert.Equal(t, problem.Problem{Code: tc.code, Message: tc.message}, problem.Of(tc.err))
		})
	}
}
