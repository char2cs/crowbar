package ingest_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestRowLive_AnUnrecordedDraftIsSnapshotAndSalvagedOnExit(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		withTurn(mapfix.Delta(model.HookMessageDelta, "m1", "partial words"), "pt-1"),
	)

	frames := f.Ingest.Snapshot(draftfix.TestChat, f.State(t))
	exit, err := f.Ingest.ExitRows(f.State(t), draftfix.TestChat, draftfix.TestRunner)

	require.Len(t, frames, 1)
	assert.Equal(t, "partial words", frames[0].Text)
	require.NoError(t, err)
	require.Len(t, exit, 1)
	assert.Equal(t, "partial words", mapfix.BodyOf[ledger.AssistantText](t, exit[0]).Text)
}

func TestRowLive_ADraftOfAnotherRunnerIsNotSalvaged(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		mapfix.Delta(model.HookMessageDelta, "m1", "partial"),
	)

	exit, err := f.Ingest.ExitRows(f.State(t), draftfix.TestChat, "run-2")

	require.NoError(t, err)
	assert.Empty(t, exit)
}

func TestRowLive_TheLiveDiffIsTheLastOneTheRunnerReported(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		model.CanonicalEvent{Kind: model.HookDiffUpdate, Delta: &model.MessageDelta{TurnID: "pt-1", Text: "+one"}},
		model.CanonicalEvent{Kind: model.HookDiffUpdate, Delta: &model.MessageDelta{TurnID: "pt-1", Text: "+two"}},
	)

	assert.Equal(t, "+two", f.Ingest.LiveDiff(draftfix.TestChat, draftfix.TestRunner))
	assert.Empty(t, f.Ingest.LiveDiff(draftfix.TestChat, "run-2"))
}

func TestRowLive_ARetiredRunnerLeavesNoDraftBehind(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		mapfix.Delta(model.HookMessageDelta, "m1", "partial"),
	)

	f.Ingest.Retire(t.Context(), draftfix.TestChat, draftfix.TestRunner)

	assert.Empty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))
}

func usageReport() model.Telemetry {
	return model.Telemetry{Source: model.TelemetrySourceCallback, Cost: &model.SessionCost{}}
}

func TestTelemetryRecord_AnEmptyReportIsNoReport(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)

	err := f.Ingest.RecordTelemetry(t.Context(), f.Runner, f.Agent.Bundle(), []byte(`{}`), model.ChannelHooks)

	require.NoError(t, err)
	_, ok := f.RecordedTelemetry.Get(draftfix.TestChat)
	assert.False(t, ok)
	assert.Empty(t, f.Frames.RecordedTelemetry)
}

func TestTelemetryRecord_AReportIsHeldAndPushedOnlyToTheChatSurface(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		OnSurface bool
		pushed    int
	}{
		"on the chat surface": {true, 1},
		"on the terminal":     {false, 0},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Agent.RecordedTelemetry = usageReport()
			f.Surface.OnSurface = tc.OnSurface

			err := f.Ingest.RecordTelemetry(t.Context(), f.Runner, f.Agent.Bundle(), []byte(`{}`), model.ChannelHooks)

			require.NoError(t, err)
			_, ok := f.RecordedTelemetry.Get(draftfix.TestChat)
			assert.True(t, ok)
			assert.Len(t, f.Frames.RecordedTelemetry, tc.pushed)
		})
	}
}

func TestTelemetryRecord_AReportThatCannotBeParsedIsUnprocessable(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.TelemetryErr = errors.New("not json")

	err := f.Ingest.RecordTelemetry(t.Context(), f.Runner, f.Agent.Bundle(), []byte(`not json`), model.ChannelHooks)

	require.ErrorIs(t, err, problem.ErrUnprocessable)
}

func TestTelemetryRecord_AReportOfAChatGoneIsNotFound(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Runner.CurrentChatID = ""

	err := f.Ingest.RecordTelemetry(t.Context(), f.Runner, f.Agent.Bundle(), []byte(`{}`), model.ChannelHooks)

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestTelemetryRecord_ForgettingAChatsTelemetryDropsItAndItsFrame(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.RecordedTelemetry = usageReport()
	require.NoError(t, f.Ingest.RecordTelemetry(t.Context(), f.Runner, f.Agent.Bundle(), []byte(`{}`), model.ChannelHooks))

	f.Ingest.ForgetTelemetry(t.Context(), draftfix.TestChat)

	_, ok := f.RecordedTelemetry.Get(draftfix.TestChat)
	assert.False(t, ok)
	assert.Equal(t, []string{draftfix.TestChat}, f.Frames.Gone)
}
