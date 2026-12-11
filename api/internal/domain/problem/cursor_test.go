package problem_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOf_WalksTheChainToTheCodedMessage(t *testing.T) {
	cause := errors.New("disk full")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"coded message with cause", fmt.Errorf("save: %w", fmt.Errorf("%w: %w", problem.New(problem.Conflict, "busy"), cause)), "busy: disk full"},
		{"coded without message or cause", fmt.Errorf("save: %w", &problem.Error{Code: problem.Conflict}), "internal error"},
		{"coded with cause only", fmt.Errorf("save: %w", &problem.Error{Code: problem.Conflict, Err: cause}), "save: disk full"},
		{"plain chain", fmt.Errorf("save: %w", cause), "save: disk full"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.Of(tc.err).Message)
		})
	}
}
