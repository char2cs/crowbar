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
}

func (o *observed) ApplyLedger(
	context.Context,
	string,
	snapshot.LedgerChange,
) store.BusyFlip {
	o.calls = append(o.calls, "apply")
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
	changed := recovery.NewLedgerSubscriber(seen, seen, seen, seen, seen, nil, nil)
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", session.TurnStarted{})
	require.NoError(t, err)

	changed("t1", []ledger.Row{started}, ledger.State{})
	woken := len(seen.calls)
	seen.calls = nil
	changed("t1", []ledger.Row{{Kind: ledger.KindMove}}, ledger.State{})

	assert.Len(t, seen.calls, woken-1)
}
