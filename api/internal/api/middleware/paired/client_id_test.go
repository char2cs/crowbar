package paired_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
)

func callerContext(
	remote *paired.Client,
) context.Context {
	if remote != nil {
		return paired.With(context.Background(), *remote)
	}
	return context.Background()
}

func TestClientID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		remote *paired.Client
		want   string
	}{
		{name: "the local socket", want: "local"},
		{name: "a paired client", remote: &paired.Client{ID: "phone"}, want: "phone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, paired.ClientID(callerContext(tt.remote)))
		})
	}
}
