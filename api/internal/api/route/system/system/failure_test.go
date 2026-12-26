package system_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/system"
)

func TestFailureMessage(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		message string
	}{
		{name: "not a directory", err: system.ErrNotDir, message: "path is not a directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualError(t, tc.err, tc.message)
		})
	}
}
