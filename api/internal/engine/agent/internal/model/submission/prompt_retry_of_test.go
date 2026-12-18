package submission_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func TestPromptRetryOf(t *testing.T) {
	tests := []struct {
		name string
		ctx  func() context.Context
		want string
	}{
		{"a retried request", func() context.Context { return domain.WithPromptRetryOf(context.Background(), "req-1") }, "req-1"},
		{"an empty request id", func() context.Context { return domain.WithPromptRetryOf(context.Background(), "") }, ""},
		{"a plain context", context.Background, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, submission.RetryOf(tt.ctx()))
		})
	}
}
