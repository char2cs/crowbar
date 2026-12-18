package commit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestIngestManual_AnArmedCompactionIsMarkedAsAskedOnce(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Ingest.ArmManualCompaction(draftfix.TestChat)

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookCompactPre})
	started := mapfix.BodyOf[ledger.Marker](t, f.Rows()[len(f.Rows())-1])
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookCompactPost})
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookCompactPre})
	again := mapfix.BodyOf[ledger.Marker](t, f.Rows()[len(f.Rows())-1])

	assert.Equal(t, "manual", started.Detail)
	assert.Empty(t, again.Detail)
}

func TestIngestManual_AnUnarmedCompactionIsNotMarkedAsAsked(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookCompactPre})

	assert.Empty(t, mapfix.BodyOf[ledger.Marker](t, f.Rows()[len(f.Rows())-1]).Detail)
}

func TestIngestManual_ForgettingTheChatDisarmsIt(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Ingest.ArmManualCompaction(draftfix.TestChat)
	f.Ingest.ForgetChat(draftfix.TestChat)

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookCompactPre})

	assert.Empty(t, mapfix.BodyOf[ledger.Marker](t, f.Rows()[len(f.Rows())-1]).Detail)
}
