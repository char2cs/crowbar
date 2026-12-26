package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/console"
)

func TestFailureMessage(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		message string
	}{
		{name: "level", err: console.ErrLevel, message: "level must be debug, info, warn or error"},
		{name: "since", err: console.ErrSince, message: "since must be an unsigned integer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualError(t, tc.err, tc.message)
		})
	}
}
