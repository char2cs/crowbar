package trace_test

import (
	"context"
	"testing"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

func TestOf(t *testing.T) {
	tests := []struct {
		name  string
		ctx   func() context.Context
		want  domaintrace.ID
		found bool
	}{
		{name: "traced", ctx: func() context.Context { return trace.With(context.Background(), "t1") }, want: "t1", found: true},
		{name: "untraced", ctx: context.Background},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := trace.Of(tt.ctx())

			require.Equal(t, tt.found, found)
			require.Equal(t, tt.want, got)
		})
	}
}
