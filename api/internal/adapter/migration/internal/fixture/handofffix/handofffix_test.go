package handofffix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
)

func TestLockFlags(t *testing.T) {
	cases := map[string]struct {
		got  *bool
		want bool
	}{
		"held":     {handofffix.LockHeld(), true},
		"released": {handofffix.Released(), false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, *tc.got)
		})
	}
}
