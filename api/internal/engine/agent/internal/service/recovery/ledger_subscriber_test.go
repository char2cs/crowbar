package recovery_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/recovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
)

type observed struct {
	calls []string
	busy  []bool
}

func (o *observed) ApplyLedger(
	_ context.Context,
	_ string,
	change snapshot.LedgerChange,
) store.BusyFlip {
	o.calls = append(o.calls, "apply")
	o.busy = append(o.busy, change.Facts.Busy)
	return store.BusyFlip{}
}

func (o *observed) Appended(
	string,
	[]ledger.Row,
) {
	o.calls = append(o.calls, "publish")
}

func (o *observed) Changed(
	string,
	ledger.State,
) {
	o.calls = append(o.calls, "changed")
}

func (o *observed) Begin(
	string,
) bool {
	o.calls = append(o.calls, "begin")
	return true
}

func (o *observed) End(
	string,
) bool {
	o.calls = append(o.calls, "end")
	return true
}

func TestNewLedgerSubscriber_AMoveRowDoesNotWakeTheMoveWatch(t *testing.T) {
	seen := &observed{}
	changed := recovery.NewLedgerSubscriber(seen, seen, seen, seen, seen, &cli{}, nil, nil, nil, nil)
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", session.TurnStarted{})
	require.NoError(t, err)

	changed("t1", []ledger.Row{started}, ledger.State{})
	woken := len(seen.calls)
	seen.calls = nil
	changed("t1", []ledger.Row{{Kind: ledger.KindMove}}, ledger.State{})

	assert.Len(t, seen.calls, woken-1)
}

type cli struct {
	owes    []bool
	waitErr error
	later   []func(ctx context.Context)
}

func (c *cli) Owes(
	context.Context,
	string,
	ledger.State,
) bool {
	if len(c.owes) == 0 {
		return false
	}
	owes := c.owes[0]
	c.owes = c.owes[1:]
	return owes
}

func (*cli) Owed(
	context.Context,
	string,
) bool {
	return false
}

func (c *cli) Await(
	context.Context,
	string,
) error {
	return c.waitErr
}

func (c *cli) View(
	_ context.Context,
	_ string,
	fn func(ledger.State) error,
) error {
	return fn(ledger.State{})
}

func (c *cli) Run(
	_ context.Context,
	work func(ctx context.Context),
) {
	c.later = append(c.later, work)
}

func (*cli) Stop() {}

func (c *cli) rest(t *testing.T) {
	t.Helper()
	require.Len(t, c.later, 1)
	work := c.later[0]
	c.later = nil
	work(t.Context())
}

func TestNewLedgerSubscriber_AThreadIsBusyUntilItsCLIRests(t *testing.T) {
	seen, handed := &observed{}, &cli{owes: []bool{true, true, false}}
	changed := recovery.NewLedgerSubscriber(seen, seen, seen, seen, seen, handed, handed, handed, nil, nil)

	changed("t1", nil, ledger.State{})
	handed.rest(t)
	handed.rest(t)

	assert.Equal(t, []bool{true, true, false}, seen.busy)
	assert.Empty(t, handed.later)
	assert.Equal(t, []string{"apply", "begin", "publish", "changed", "changed", "apply", "begin", "apply", "end"}, seen.calls)
}

func TestNewLedgerSubscriber_AWaitThatIsStoppedLeavesTheThreadAsItWas(t *testing.T) {
	seen, handed := &observed{}, &cli{owes: []bool{true}, waitErr: context.Canceled}
	changed := recovery.NewLedgerSubscriber(seen, seen, seen, seen, seen, handed, handed, handed, nil, nil)

	changed("t1", nil, ledger.State{})
	handed.rest(t)

	assert.Equal(t, []bool{true}, seen.busy)
}
