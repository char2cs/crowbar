package problem_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestError(t *testing.T) {
	cause := errors.New("disk")
	tests := []struct {
		name string
		err  *problem.Error
		want string
	}{
		{"message only", problem.New(problem.NotFound, "gone"), "gone"},
		{"cause only", &problem.Error{Code: problem.Internal, Err: cause}, "disk"},
		{"message and cause", &problem.Error{Code: problem.Internal, Message: "read", Err: cause}, "read: disk"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestError_UnwrapsItsCause(t *testing.T) {
	cause := errors.New("disk")

	require.ErrorIs(t, &problem.Error{Err: cause}, cause)
	require.NoError(t, problem.New(problem.Internal, "x").Unwrap())
}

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
