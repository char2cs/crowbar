package submission_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	domainprompt "github.com/char2cs/crowbar/api/internal/domain/prompt"

	"github.com/stretchr/testify/assert"
)

func TestPromptRetryOf(t *testing.T) {
	tests := []struct {
		name string
		ctx  func() context.Context
		want string
	}{
		{"a retried request", func() context.Context { return domainprompt.WithRetryOf(context.Background(), "req-1") }, "req-1"},
		{"an empty request id", func() context.Context { return domainprompt.WithRetryOf(context.Background(), "") }, ""},
		{"a plain context", context.Background, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, submission.RetryOf(tt.ctx()))
		})
	}
}
