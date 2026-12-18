package view_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTelemetryMapsTheReport(t *testing.T) {
	t.Parallel()

	var report agent.Telemetry
	require.NoError(t, json.Unmarshal([]byte(`{
		"Source":"probe",
		"Context":{"UsedTokens":10},
		"RateLimits":[{"ID":"5h","Label":"Five hours"}],
		"Cost":{"TotalUSD":1.5},
		"Model":{"ID":"m","DisplayName":"Model"}
	}`), &report))
	usecase := spy.NewUsecase(&spy.Agent{Report: report, Found: true}, &spy.Files{})

	view, found := usecase.Artifacts.Telemetry(t.Context(), "t1")
	data, err := json.Marshal(view)

	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `{
		"observedAt":"0001-01-01T00:00:00Z",
		"source":"probe",
		"context":{"usedTokens":10},
		"rateLimits":[{"id":"5h","label":"Five hours"}],
		"cost":{"totalUsd":1.5},
		"model":{"id":"m","displayName":"Model"}
	}`, string(data))
}

func TestTelemetryWithoutAReportIsNotFound(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{}, &spy.Files{})

	view, found := usecase.Artifacts.Telemetry(t.Context(), "t1")

	assert.False(t, found)
	assert.Equal(t, model.ThreadTelemetryView{}, view)
}
