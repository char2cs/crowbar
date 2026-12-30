package internal

import (
	"context"
	"net/netip"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type listeningCase struct {
	name string
	host string
	want func(c *Container) []string
}

func (tt listeningCase) run(
	t *testing.T,
) {
	h := testutil.FixtureHome(t)
	c, err := New(context.Background(), tt.host, nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	own, err := c.Listening()

	require.NoError(t, err)
	listed := make([]string, 0, len(own))
	for _, at := range own {
		listed = append(listed, netip.AddrPortFrom(at.Addr().Unmap(), at.Port()).String())
	}
	assert.Subset(t, listed, tt.want(c))
}

func hookAddress(
	c *Container,
) string {
	return strings.TrimPrefix(c.hooks.URL(), "http://")
}

func TestListening(t *testing.T) {
	tests := []listeningCase{
		{name: "a TCP daemon", host: "tcp://127.0.0.1:0", want: func(c *Container) []string {
			return []string{hookAddress(c), strings.TrimPrefix(c.Address(), "tcp://")}
		}},
		{name: "the device listener on every interface", host: "tcp://0.0.0.0:0", want: func(c *Container) []string {
			bound := netip.MustParseAddrPort(c.exposure.Status().Bound)
			loopback := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), bound.Port())
			return []string{hookAddress(c), loopback.String()}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestListeningOfASocketDaemonIsOnlyTheHookListener(t *testing.T) {
	h := testutil.FixtureHome(t)
	c, err := New(context.Background(), "unix://", nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	own, err := c.Listening()

	require.NoError(t, err)
	require.Len(t, own, 1)
	assert.Equal(t, hookAddress(c), own[0].String())
}
