package limiter_test

import (
	"testing"
)

func TestRedeemSourceKeying(t *testing.T) {
	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "ipv6 addresses in one /64 share a budget",
			steps: []step{
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::2]:5000", want: 429},
			},
		},
		{
			name: "ipv6 addresses in another /64 have their own budget",
			steps: []step{
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db8::1]:5000", want: 401},
				{remote: "[2001:db9::1]:5000", want: 401},
			},
		},
		{
			name: "ipv4 mapped into ipv6 shares the ipv4 budget",
			steps: []step{
				{remote: "192.0.2.7:1", want: 401},
				{remote: "192.0.2.7:1", want: 401},
				{remote: "192.0.2.7:1", want: 401},
				{remote: "192.0.2.7:1", want: 401},
				{remote: "192.0.2.7:1", want: 401},
				{remote: "[::ffff:192.0.2.7]:2", want: 429},
			},
		},
		{
			name: "unparseable remote address is keyed by its raw text",
			steps: []step{
				{remote: "unix-socket", want: 401},
				{remote: "unix-socket", want: 401},
				{remote: "unix-socket", want: 401},
				{remote: "unix-socket", want: 401},
				{remote: "unix-socket", want: 401},
				{remote: "unix-socket", want: 429},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runRedeemSteps(t, tt.steps)
		})
	}
}
