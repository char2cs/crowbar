package threadmapper_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTelemetryViewMapsTheReport(t *testing.T) {
	t.Parallel()

	var report agent.Telemetry
	require.NoError(t, json.Unmarshal([]byte(`{
		"Source":"probe",
		"Context":{"UsedTokens":10},
		"RateLimits":[{"ID":"5h","Label":"Five hours"}],
		"Cost":{"TotalUSD":1.5},
		"Model":{"ID":"m","DisplayName":"Model"}
	}`), &report))

	data, err := json.Marshal(threadmapper.TelemetryView(report))

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"observedAt":"0001-01-01T00:00:00Z",
		"source":"probe",
		"context":{"usedTokens":10},
		"rateLimits":[{"id":"5h","label":"Five hours"}],
		"cost":{"totalUsd":1.5},
		"model":{"id":"m","displayName":"Model"}
	}`, string(data))
}
