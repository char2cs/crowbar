package origin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func allowAll(
	string,
	string,
) bool {
	return true
}

func refuseAll(
	string,
	string,
) bool {
	return false
}

func matchOnly(
	origin string,
	host string,
) bool {
	return origin == "o" && host == "h"
}

func TestPolicy_Allowed(t *testing.T) {
	cases := []struct {
		name   string
		policy Policy
		want   bool
	}{
		{"delegates allow", allowAll, true},
		{"delegates refuse", refuseAll, false},
		{"passes both arguments", matchOnly, true},
		{"wraps Allowed", Allowed, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.policy.Allowed("o", "h"))
		})
	}
}
