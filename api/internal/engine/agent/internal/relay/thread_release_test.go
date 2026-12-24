package relay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainledger "github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type released struct {
	ledgerport.Reader
	mcpinject.Injector

	states  map[string]ledger.State
	owned   map[string]string
	failing bool
	held    []string
	reports []string
	drafts  []string
	relays  []string
}

type owners struct {
	ledgerport.Owners

	recorded map[string]string
}

func (o owners) RelayOwner(
	_ context.Context,
	relayID string,
) (
	string,
	bool,
	error,
) {
	chatID, ok := o.recorded[relayID]
	return chatID, ok, nil
}

type releasedSweep struct {
	ledgerport.Sweep

	record *released
}

func (s releasedSweep) Release(
	chatID string,
) {
	s.record.held = append(s.record.held, chatID)
}

func (r *released) View(
	_ context.Context,
	chatID string,
	fn func(ledger.State) error,
) error {
	if r.failing {
		return errors.New("unreadable")
	}
	return fn(r.states[chatID])
}

func (r *released) ForgetChat(
	chatID string,
) {
	r.drafts = append(r.drafts, chatID)
}

func (r *released) Unbind(
	relayID string,
) {
	r.relays = append(r.relays, relayID)
}

type forgottenReports struct{ *released }

func (f forgottenReports) Forget(
	_ context.Context,
	threadID string,
) {
	f.reports = append(f.reports, threadID)
}

func threadRelease(
	r *released,
) func(context.Context, modelrecord.Change) {
	return relay.NewThreadRelease(releasedSweep{record: r}, r, owners{recorded: r.owned}, forgottenReports{r}.Forget, r.ForgetChat, mcpinject.Injector{Applier: r})
}

func bound(
	t *testing.T,
	relayID string,
) ledger.State {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindSessionBound, "", "", session.Bound{Provider: "claude", SessionID: "s1", RelayID: relayID})
	require.NoError(t, err)
	return domainledger.Fold("t1", []ledger.Row{row})
}

func TestThreadRelease_AForgottenThreadLeavesNothingBehind(t *testing.T) {
	for _, failing := range []bool{false, true} {
		r := &released{states: map[string]ledger.State{"t1": bound(t, "relay-1")}, failing: failing}

		threadRelease(r)(t.Context(), modelrecord.Change{ThreadID: "t1", Forgotten: true})

		assert.Equal(t, []string{"t1"}, r.held)
		assert.Equal(t, []string{"t1"}, r.reports)
		assert.Equal(t, []string{"t1"}, r.drafts)
		if failing {
			assert.Empty(t, r.relays)
			continue
		}
		assert.Equal(t, []string{"relay-1"}, r.relays)
	}
}

func TestThreadRelease_AThreadThatOnlyChangedKeepsEverything(t *testing.T) {
	r := &released{}

	threadRelease(r)(t.Context(), modelrecord.Change{ThreadID: "t1"})

	assert.Empty(t, r.held)
	assert.Empty(t, r.reports)
	assert.Empty(t, r.drafts)
	assert.Empty(t, r.relays)
}

func TestThreadRelease_ARelayThatMovedToAnotherThreadStaysBound(t *testing.T) {
	r := &released{states: map[string]ledger.State{"t1": bound(t, "relay-1")}, owned: map[string]string{"relay-1": "t2"}}

	threadRelease(r)(t.Context(), modelrecord.Change{ThreadID: "t1", Forgotten: true})

	assert.Empty(t, r.relays)
}
