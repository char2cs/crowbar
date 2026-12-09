package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestNewProblem(t *testing.T) {
	tests := []struct {
		name    string
		code    model.ProblemCode
		message string
	}{
		{"a conflict", model.ProblemConflict, "already running"},
		{"a lost session", model.ProblemSessionLost, "session lost"},
		{"an empty message", model.ProblemNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := model.NewProblem(tt.code, tt.message)

			require.NotNil(t, got)
			assert.Equal(t, tt.code, got.Code)
			assert.Equal(t, tt.message, got.Message)
			var asProblem *model.ProblemError
			assert.ErrorAs(t, got, &asProblem)
		})
	}
}

func TestProblemErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code model.ProblemCode
	}{
		{"not found", model.ErrProblemNotFound, model.ProblemNotFound},
		{"conflict", model.ErrProblemConflict, model.ProblemConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *model.ProblemError
			require.ErrorAs(t, tt.err, &got)
			assert.Equal(t, tt.code, got.Code)
		})
	}
}
