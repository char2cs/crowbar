package problem_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCodeOf_FindsCodesAcrossTheTree(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want problem.Code
	}{
		{"joined branches", errors.Join(errors.New("x"), fmt.Errorf("y: %w", problem.ErrUnauthorized)), problem.Unauthorized},
		{"single wrap", fmt.Errorf("y: %w", problem.ErrConflict), problem.Conflict},
		{"uncoded", errors.New("x"), problem.Internal},
		{"nil", nil, problem.Internal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}
