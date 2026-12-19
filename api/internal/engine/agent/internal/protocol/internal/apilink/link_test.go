package apilink_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apilink"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"

	"github.com/stretchr/testify/assert"
)

func TestLinkSwap(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	tests := []struct {
		name     string
		ctx      context.Context
		wantSwap bool
	}{
		{"live context swaps", t.Context(), true},
		{"cancelled context keeps the old connection", cancelled, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, second := &apiwire.Wire{}, &apiwire.Wire{}
			link := apilink.New(first)

			assert.Equal(t, tc.wantSwap, link.Swap(tc.ctx, second))

			want := first
			if tc.wantSwap {
				want = second
			}
			assert.Same(t, want, link.Current())
		})
	}
}
