package problem_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProblem(t *testing.T) {
	tests := []struct {
		name    string
		code    problem.Code
		message string
	}{
		{"a conflict", problem.Conflict, "already running"},
		{"a lost session", problem.SessionLost, "session lost"},
		{"an empty message", problem.NotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := problem.New(tt.code, tt.message)

			require.NotNil(t, got)
			assert.Equal(t, tt.code, got.Code)
			assert.Equal(t, tt.message, got.Message)
			var asProblem *problem.Error
			assert.ErrorAs(t, got, &asProblem)
		})
	}
}

func TestProblemErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code problem.Code
	}{
		{"not found", problem.ErrNotFound, problem.NotFound},
		{"conflict", problem.ErrConflict, problem.Conflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *problem.Error
			require.ErrorAs(t, tt.err, &got)
			assert.Equal(t, tt.code, got.Code)
		})
	}
}

func TestRefused_TellsADefiniteAnswerFromAFailure(t *testing.T) {
	assert.True(t, problem.Refused(fmt.Errorf("move: %w", problem.ErrNotFound)))
	assert.False(t, problem.Refused(errors.New("disk I/O error")))
}
