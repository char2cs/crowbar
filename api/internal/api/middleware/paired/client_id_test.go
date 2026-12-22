package paired_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
)

func TestClientID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{name: "the local socket", ctx: context.Background(), want: "local"},
		{name: "a paired client", ctx: paired.With(context.Background(), storedClient()), want: "c1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, paired.ClientID(tt.ctx))
		})
	}
}
