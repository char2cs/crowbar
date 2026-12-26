package bootgate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/bootgate"
)

func TestError_ReadsAsItsText(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{bootgate.ErrNoReporter, "bootgate: New requires a Reporter"},
		{bootgate.ErrNoMiddleware, "bootgate: New requires a Middleware"},
		{bootgate.ErrNoHandler, "bootgate: Open requires a handler"},
	}
	for _, tt := range tests {
		assert.EqualError(t, tt.err, tt.want)
	}
}
