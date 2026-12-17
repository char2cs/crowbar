package domain_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestPromptRetryOf(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(*testing.T) context.Context
		want string
	}{
		{name: "an untouched context has no retry", ctx: (*testing.T).Context},
		{name: "an empty request id leaves the context alone", ctx: func(t *testing.T) context.Context {
			return domain.WithPromptRetryOf(t.Context(), "")
		}},
		{name: "a request id is carried", ctx: func(t *testing.T) context.Context {
			return domain.WithPromptRetryOf(t.Context(), "req-1")
		}, want: "req-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, domain.PromptRetryOf(tt.ctx(t)))
		})
	}
}
