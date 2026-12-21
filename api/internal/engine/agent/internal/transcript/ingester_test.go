package transcript_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestIngest_ForgettingAChatDropsWhatItHeldInMemory(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.EndsAtAction = true
	f.DispatchOn(t, model.ChannelHooks,
		canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		mapfix.Delta(canonical.HookMessageDelta, "m1", "partial words"),
	)
	require.NotEmpty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))

	f.Ingest.ForgetChat(draftfix.TestChat)

	assert.Empty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))
}

func TestIngest_AMarkIsAppendedToTheRunnersChat(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	marker := mapfix.Row(t, modelledger.KindMarker, "", "", session.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})

	require.NoError(t, f.Ingest.Mark(t.Context(), f.Runner, marker))

	last := f.Rows()[len(f.Rows())-1]
	assert.Equal(t, modelledger.KindMarker, last.Kind)
}

func TestIngest_AMarkOfAChatGoneIsRefused(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	marker := mapfix.Row(t, modelledger.KindMarker, "", "", session.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})
	f.Runner.CurrentChatID = ""

	err := f.Ingest.Mark(t.Context(), f.Runner, marker)

	require.Error(t, err)
}
