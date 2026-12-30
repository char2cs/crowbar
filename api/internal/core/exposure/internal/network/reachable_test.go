package network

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
	loopbackOnly := func() (
		[]net.Addr,
		error,
	) {
		return []net.Addr{cidr(t, "127.0.0.1/8")}, nil
	}
	named := func() string { return "studio-mac.local" }
	nameless := func() string { return "" }
	cases := []reachableCase{
		{name: "specific host has no name beside it", bound: "10.0.0.5:3737", interfaces: lan, localName: named, want: []string{"10.0.0.5:3737"}},
		{name: "wildcard lists LAN addresses", bound: "0.0.0.0:3737", interfaces: lan, localName: nameless, want: []string{"192.168.1.20:3737"}},
		{
			name: "the local name comes after the numbers", bound: "0.0.0.0:4000", interfaces: lan, localName: named,
			want: []string{"192.168.1.20:4000", "studio-mac.local:4000"},
		},
		{name: "no network is no name", bound: "0.0.0.0:3737", interfaces: loopbackOnly, localName: named},
		{name: "interfaces fail", bound: "0.0.0.0:3737", interfaces: failing, localName: named},
		{name: "unparsable", bound: "nonsense", interfaces: lan, localName: named},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Reachable(tc.bound, tc.interfaces, tc.localName))
		})
	}
}

type reachableCase struct {
	name       string
	bound      string
	interfaces func() ([]net.Addr, error)
	localName  func() string
	want       []string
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
			assert.Equal(t, tc.want, IsExposed(tc.host))
		})
	}
}
