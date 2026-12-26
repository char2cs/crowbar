package subscription_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseScope_RefusesEveryOtherString(t *testing.T) {
	tests := []string{
		"", "nope", "nope:x", "projects", "ws:w1", "git:w1", "forge:w1",
		"space", "space:", "chat", "chat:", "operations:x", ":x", "Space:s1",
	}
	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			_, err := subscription.Parse(raw)

			require.Error(t, err)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
