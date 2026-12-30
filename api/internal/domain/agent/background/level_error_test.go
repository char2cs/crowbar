package background_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestLevelError(t *testing.T) {
	refused := fmt.Errorf("start: %w", &background.LevelError{Provider: "hermit", Level: "trusted"})
	tests := []struct {
		name   string
		target error
		want   bool
	}{
		{name: "is the refusal", target: background.ErrLevelRefused, want: true},
		{name: "is no other error", target: errors.New("refused")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, errors.Is(refused, tc.target))
			assert.ErrorContains(t, refused, `provider "hermit" has no permission level "trusted"`)
		})
	}
}

func TestLevelError_IsARefusalToCrowbarToo(t *testing.T) {
	refused := fmt.Errorf("start: %w", &background.LevelError{Provider: "hermit", Level: "trusted"})

	assert.True(t, problem.Refused(refused), "a create that can never succeed is closed, not retried")
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(refused))
}
