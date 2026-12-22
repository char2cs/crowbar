package auth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
)

func TestFailureMessage(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		message string
	}{
		{name: "revoked", err: auth.ErrClientRevoked, message: "auth: client was revoked during the upgrade"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualError(t, tc.err, tc.message)
		})
	}
}
