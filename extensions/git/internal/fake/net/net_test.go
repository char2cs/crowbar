package net_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
)

type fetchCase struct {
	name     string
	request  net.NetRequest
	want     net.NetResponse
	wantKind fault.ErrorKind
}

func (c fetchCase) run(t *testing.T) {
	network := net.NewNet(fault.NewFaults())
	network.Respond("GET", "https://api.github.com/repos/a/b", net.NetResponse{Status: 200, Body: []byte("{}")})
	got, err := network.Fetch(c.request)
	expect.Equal(t, network.Requests(), []net.NetRequest{c.request})
	if c.wantKind != "" {
		expect.Kind(t, err, c.wantKind)
		return
	}
	expect.NoError(t, err)
	expect.Equal(t, got, c.want)
}

func TestNetFetch(t *testing.T) {
	cases := []fetchCase{
		{
			name:    "routed request gets its response",
			request: net.NetRequest{Method: "GET", URL: "https://api.github.com/repos/a/b"},
			want:    net.NetResponse{Status: 200, Body: []byte("{}")},
		},
		{
			name:     "other method is unrouted",
			request:  net.NetRequest{Method: "POST", URL: "https://api.github.com/repos/a/b"},
			wantKind: fault.KindUnavailable,
		},
		{
			name:     "other url is unrouted",
			request:  net.NetRequest{Method: "GET", URL: "https://example.com"},
			wantKind: fault.KindUnavailable,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNetInjectedFault(t *testing.T) {
	faults := fault.NewFaults()
	network := net.NewNet(faults)
	faults.Inject(fault.CallNetFetch, fault.NewError(fault.KindTimeout, "slow"), 1)
	_, err := network.Fetch(net.NetRequest{})
	expect.Kind(t, err, fault.KindTimeout)
	expect.Equal(t, len(network.Requests()), 0)
}
