package option_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
)

func TestAttentionKnown(t *testing.T) {
	tests := []struct {
		name      string
		attention option.Attention
		want      bool
	}{
		{"none", option.AttentionNone, true},
		{"waiting", option.AttentionWaiting, true},
		{"failed", option.AttentionFailed, true},
		{"anything else", "loud", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.attention.Known())
		})
	}
}
