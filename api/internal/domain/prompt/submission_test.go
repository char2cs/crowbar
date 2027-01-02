package prompt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/prompt"

	"github.com/stretchr/testify/assert"
)

func TestPromptFromPerson(t *testing.T) {
	assert.False(t, prompt.FromPerson(t.Context()), "nobody is taken for a person unasked")
	assert.True(t, prompt.FromPerson(prompt.WithRetryOf(prompt.WithPerson(t.Context()), "req-1")))
}

func TestPromptRetryOf(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(*testing.T) context.Context
		want string
	}{
		{name: "an untouched context has no retry", ctx: (*testing.T).Context},
		{name: "an empty request id leaves the context alone", ctx: func(t *testing.T) context.Context {
			t.Helper()
			return prompt.WithRetryOf(t.Context(), "")
		}},
		{name: "a request id is carried", ctx: func(t *testing.T) context.Context {
			t.Helper()
			return prompt.WithRetryOf(t.Context(), "req-1")
		}, want: "req-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, prompt.RetryOf(tt.ctx(t)))
		})
	}
}
