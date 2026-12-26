package threadargument_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestRequireThread(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want error
	}{
		{"empty id", "", threadargument.ErrThreadRequired},
		{"filled id", "t1", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorIs(t, threadargument.RequireThread(tc.id), tc.want)
		})
	}
}
