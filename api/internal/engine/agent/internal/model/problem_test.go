package model_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestProblemOf(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code model.ProblemCode
	}{
		{"a sentinel", model.ErrProblemTimeout, problem.Timeout},
		{"a wrapped sentinel", fmt.Errorf("op: %w", model.ErrProblemBadGateway), model.ProblemBadGateway},
		{"a typed problem", model.NewProblem(model.ProblemConflict, "busy"), model.ProblemConflict},
		{"unavailable", model.ErrProblemUnavailable, problem.Unavailable},
		{"failed dependency", model.ErrProblemFailedDependency, model.ProblemFailedDependency},
		{"a plain error", errors.New("boom"), problem.Internal},
		{"nil", nil, problem.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, model.ProblemOf(tt.err).Code)
		})
	}
}
