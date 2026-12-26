package threadargument_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestCheckSurface(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		surface string
		want    error
	}{
		{"unknown", "tty", threadargument.ErrUnknownSurface},
		{"chat", "chat", nil},
		{"terminal", "terminal", nil},
		{"unset", "", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorIs(t, threadargument.CheckSurface(tc.surface), tc.want)
		})
	}
}
