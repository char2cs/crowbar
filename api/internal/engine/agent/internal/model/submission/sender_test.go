package submission_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func TestSenderOf(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(context.Context) context.Context
		want background.Author
	}{
		{
			name: "a request that names nobody comes from a person",
			ctx:  func(ctx context.Context) context.Context { return ctx },
			want: background.AuthorPerson,
		},
		{
			name: "the named sender outlives a detached request",
			ctx: func(ctx context.Context) context.Context {
				return context.WithoutCancel(submission.WithSender(ctx, background.AuthorExtension))
			},
			want: background.AuthorExtension,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, submission.SenderOf(tc.ctx(t.Context())))
		})
	}
}
