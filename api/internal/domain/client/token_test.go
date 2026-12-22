package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/client"
)

func TestHashTokenIsDeterministicAndDistinct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		left   string
		right  string
		wantEq bool
	}{
		{name: "same input hashes equal", left: "a", right: "a", wantEq: true},
		{name: "different inputs hash apart", left: "a", right: "b", wantEq: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.wantEq, client.HashToken(tc.left) == client.HashToken(tc.right))
		})
	}
}
