package domain_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestTraceIDFrom(t *testing.T) {
	tests := []struct {
		name  string
		ctx   func() context.Context
		want  domain.TraceID
		found bool
	}{
		{"stored", func() context.Context { return domain.WithTraceID(context.Background(), "abc") }, "abc", true},
		{"absent", context.Background, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := domain.TraceIDFrom(tt.ctx())

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.found, found)
		})
	}
}
