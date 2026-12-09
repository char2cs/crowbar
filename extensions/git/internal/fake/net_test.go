package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type fetchCase struct {
	name     string
	request  fake.NetRequest
	want     fake.NetResponse
	wantKind fake.ErrorKind
}

func (c fetchCase) run(t *testing.T) {
	network := fake.NewNet(fake.NewFaults())
	network.Respond("GET", "https://api.github.com/repos/a/b", fake.NetResponse{Status: 200, Body: []byte("{}")})
	got, err := network.Fetch(c.request)
	requireEqual(t, network.Requests(), []fake.NetRequest{c.request})
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.want)
}

func TestNetFetch(t *testing.T) {
	cases := []fetchCase{
		{
			name:    "routed request gets its response",
			request: fake.NetRequest{Method: "GET", URL: "https://api.github.com/repos/a/b"},
			want:    fake.NetResponse{Status: 200, Body: []byte("{}")},
		},
		{
			name:     "other method is unrouted",
			request:  fake.NetRequest{Method: "POST", URL: "https://api.github.com/repos/a/b"},
			wantKind: fake.KindUnavailable,
		},
		{
			name:     "other url is unrouted",
			request:  fake.NetRequest{Method: "GET", URL: "https://example.com"},
			wantKind: fake.KindUnavailable,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNetInjectedFault(t *testing.T) {
	faults := fake.NewFaults()
	network := fake.NewNet(faults)
	faults.Inject(fake.CallNetFetch, fake.NewError(fake.KindTimeout, "slow"), 1)
	_, err := network.Fetch(fake.NetRequest{})
	requireKind(t, err, fake.KindTimeout)
	requireEqual(t, len(network.Requests()), 0)
}
