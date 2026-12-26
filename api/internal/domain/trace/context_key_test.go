package trace_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/stretchr/testify/assert"
)

func TestTraceIDFrom(t *testing.T) {
	tests := []struct {
		name  string
		ctx   func() context.Context
		want  trace.ID
		found bool
	}{
		{"stored", func() context.Context { return trace.WithID(context.Background(), "abc") }, "abc", true},
		{"absent", context.Background, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := trace.IDFrom(tt.ctx())

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.found, found)
		})
	}
}
