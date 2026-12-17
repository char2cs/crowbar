package exposure

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cidr(
	t *testing.T,
	s string,
) net.Addr {
	t.Helper()
	ip, n, err := net.ParseCIDR(s)
	require.NoError(t, err)
	n.IP = ip
	return n
}

func TestReachable(t *testing.T) {
	lan := func() (
		[]net.Addr,
		error,
	) {
		return []net.Addr{cidr(t, "192.168.1.20/24"), cidr(t, "127.0.0.1/8"), cidr(t, "fe80::1/64")}, nil
	}
	failing := func() (
		[]net.Addr,
		error,
	) {
		return nil, errors.New("no interfaces")
	}
	cases := []struct {
		name       string
		bound      string
		interfaces func() ([]net.Addr, error)
		want       []string
	}{
		{name: "specific host", bound: "10.0.0.5:3737", interfaces: lan, want: []string{"10.0.0.5:3737"}},
		{name: "wildcard lists LAN addresses", bound: "0.0.0.0:3737", interfaces: lan, want: []string{"192.168.1.20:3737"}},
		{name: "interfaces fail", bound: "0.0.0.0:3737", interfaces: failing},
		{name: "unparsable", bound: "nonsense", interfaces: lan},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, reachable(tc.bound, tc.interfaces))
		})
	}
}

func TestIsExposed(t *testing.T) {
	cases := []struct {
		host string
		want bool
	}{
		{host: "0.0.0.0", want: true},
		{host: "127.0.0.1", want: false},
		{host: "localhost", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			assert.Equal(t, tc.want, isExposed(tc.host))
		})
	}
}
