package subscription_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefusal_ClosesTheScopeWithTheProblemOfTheError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code problem.Code
	}{
		{"not found", fmt.Errorf("gate: %w", problem.ErrNotFound), problem.NotFound},
		{"invalid", problem.New(problem.InvalidArgument, "stream: invalid"), problem.InvalidArgument},
		{"unclassified", fmt.Errorf("boom"), problem.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			frame := subscription.Refusal("space:s1", tt.err)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, "space:s1", frame.Scope)
			assert.Equal(t, wire.ReasonRefused, frame.Reason)
			assert.Equal(t, tt.code, frame.Problem.Code)
		})
	}
}
