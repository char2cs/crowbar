package wire_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestWindowBytes_RoundTripsOnlyPositiveValues(t *testing.T) {
	cases := []struct {
		name string
		in   int64
		want int64
	}{
		{"positive", 4096, 4096},
		{"zero", 0, 0},
		{"negative", -1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := wire.WithWindowBytes(context.Background(), tc.in)
			assert.Equal(t, tc.want, wire.WindowBytes(ctx))
		})
	}
}
