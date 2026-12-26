package admission_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
)

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name string
		Err  error
		want bool
	}{
		{"a not-found problem", problem.ErrNotFound, true},
		{"a wrapped not-found problem", fmt.Errorf("get: %w", problem.ErrNotFound), true},
		{"another problem", problem.ErrConflict, false},
		{"a plain error", errors.New("boom"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, admission.NotFound(tt.Err))
		})
	}
}
