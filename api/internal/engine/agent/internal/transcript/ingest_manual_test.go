package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestIngestManual_AnArmedCompactionIsMarkedAsAskedOnce(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.ingest.ArmManualCompaction(testChat)

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPre})
	started := bodyOf[ledger.Marker](t, f.rows()[len(f.rows())-1])
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPost})
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPre})
	again := bodyOf[ledger.Marker](t, f.rows()[len(f.rows())-1])

	assert.Equal(t, "manual", started.Detail)
	assert.Empty(t, again.Detail)
}

func TestIngestManual_AnUnarmedCompactionIsNotMarkedAsAsked(
	t *testing.T,
) {
	f := newIngestFixture(t)

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPre})

	assert.Empty(t, bodyOf[ledger.Marker](t, f.rows()[len(f.rows())-1]).Detail)
}

func TestIngestManual_ForgettingTheChatDisarmsIt(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.ingest.ArmManualCompaction(testChat)
	f.ingest.ForgetChat(testChat)

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPre})

	assert.Empty(t, bodyOf[ledger.Marker](t, f.rows()[len(f.rows())-1]).Detail)
}
