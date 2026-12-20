package testkit

import (
	"context"
	"sync"
	"testing"
	"time"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	Wait         = 5 * time.Second
	BasicScript  = "steps:\n  - do: text\n    text: hi\n"
	eventsBuffer = 256
	asksBuffer   = 16
	exitsBuffer  = 4
)

type Rig struct {
	t       *testing.T
	Gateway *hermesfake.Gateway
	Client  *WirePeer
	Exits   chan int
	Relays  *RelayFarm
	mu      sync.Mutex
	delays  []time.Duration
}

func NewRig(
	t *testing.T,
	source string,
) *Rig {
	t.Helper()
	parsed, err := script.Parse([]byte(source))
	require.NoError(t, err)
	return NewRigFor(t, parsed)
}

func NewRigFor(
	t *testing.T,
	parsed script.Script,
) (
	r *Rig,
) {
	t.Helper()
	r = &Rig{t: t, Exits: make(chan int, exitsBuffer), Relays: &RelayFarm{}}
	deps := ambient.Deps{
		Sleep: r.sleep,
		Exit:  func(code int) { r.Exits <- code },
		Spawn: r.Relays.Spawn,
	}
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, deps)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r.Gateway = gateway
	r.Client = r.Dial()
	return r
}

func (r *Rig) sleep(
	ctx context.Context,
	delay time.Duration,
) error {
	r.mu.Lock()
	r.delays = append(r.delays, delay)
	r.mu.Unlock()
	return ctx.Err()
}

func (r *Rig) Slept() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Duration(nil), r.delays...)
}

func (r *Rig) Dial() *WirePeer {
	r.t.Helper()
	return Dial(r.t, r.Gateway)
}
