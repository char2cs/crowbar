package transcript_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func usageReport() model.Telemetry {
	return model.Telemetry{Source: model.TelemetrySourceCallback, Cost: &model.SessionCost{}}
}

func TestTelemetryRecord_AnEmptyReportIsNoReport(
	t *testing.T,
) {
	f := newIngestFixture(t)

	err := f.ingest.RecordTelemetry(t.Context(), f.runner, f.agent.bundle(), []byte(`{}`), model.ChannelHooks)

	require.NoError(t, err)
	_, ok := f.ingest.Telemetry(testChat)
	assert.False(t, ok)
	assert.Empty(t, f.frames.telemetry)
}

func TestTelemetryRecord_AReportIsHeldAndPushedOnlyToTheChatSurface(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		onSurface bool
		pushed    int
	}{
		"on the chat surface": {true, 1},
		"on the terminal":     {false, 0},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.agent.telemetry = usageReport()
			f.surface.onSurface = tc.onSurface

			err := f.ingest.RecordTelemetry(t.Context(), f.runner, f.agent.bundle(), []byte(`{}`), model.ChannelHooks)

			require.NoError(t, err)
			_, ok := f.ingest.Telemetry(testChat)
			assert.True(t, ok)
			assert.Len(t, f.frames.telemetry, tc.pushed)
		})
	}
}

func TestTelemetryRecord_AReportThatCannotBeParsedIsUnprocessable(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.telemetryErr = errors.New("not json")

	err := f.ingest.RecordTelemetry(t.Context(), f.runner, f.agent.bundle(), []byte(`not json`), model.ChannelHooks)

	require.ErrorIs(t, err, problem.ErrUnprocessable)
}

func TestTelemetryRecord_AReportOfAChatGoneIsNotFound(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.runner.CurrentChatID = ""

	err := f.ingest.RecordTelemetry(t.Context(), f.runner, f.agent.bundle(), []byte(`{}`), model.ChannelHooks)

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestTelemetryRecord_ForgettingAChatsTelemetryDropsItAndItsFrame(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.telemetry = usageReport()
	require.NoError(t, f.ingest.RecordTelemetry(t.Context(), f.runner, f.agent.bundle(), []byte(`{}`), model.ChannelHooks))

	f.ingest.ForgetTelemetry(t.Context(), testChat)

	_, ok := f.ingest.Telemetry(testChat)
	assert.False(t, ok)
	assert.Equal(t, []string{testChat}, f.frames.gone)
}
