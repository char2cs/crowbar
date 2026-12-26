package system_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/system"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

type perfEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		Enabled bool          `json:"enabled"`
		Samples []perf.Sample `json:"samples"`
	} `json:"data"`
}

func doPerf(
	t *testing.T,
	ring *perf.Ring,
	method string,
	target string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	system.Register(r.Group("/v1"), ring)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, http.NoBody))
	return rec
}

func armedRing() *perf.Ring {
	ring := perf.New()
	ring.Enable()
	ring.Record("git.diff", 12*time.Millisecond)
	return ring
}

func staleRing() *perf.Ring {
	ring := armedRing()
	ring.Disable()
	return ring
}

func TestPerfGet(t *testing.T) {
	tests := []struct {
		name    string
		ring    func() *perf.Ring
		armed   bool
		samples int
	}{
		{name: "returns recorded samples", ring: armedRing, armed: true, samples: 1},
		{name: "empty ring serialises as array", ring: perf.New, armed: false, samples: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doPerf(t, tt.ring(), http.MethodGet, "/v1/system/perf")

			require.Equal(t, http.StatusOK, rec.Code)
			var got perfEnvelope
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
			assert.True(t, got.Success)
			assert.Equal(t, tt.armed, got.Data.Enabled)
			assert.Len(t, got.Data.Samples, tt.samples)
			assert.Contains(t, rec.Body.String(), `"samples":[`)
		})
	}
}

func TestPerfSet(t *testing.T) {
	tests := []struct {
		name        string
		ring        func() *perf.Ring
		target      string
		wantCode    int
		wantEnabled bool
		wantCleared bool
	}{
		{name: "arms and clears", ring: staleRing, target: "/v1/system/perf?enabled=true", wantCode: http.StatusOK, wantEnabled: true, wantCleared: true},
		{name: "disarms", ring: armedRing, target: "/v1/system/perf?enabled=false", wantCode: http.StatusOK, wantEnabled: false, wantCleared: true},
		{name: "missing enabled rejected", ring: armedRing, target: "/v1/system/perf", wantCode: http.StatusBadRequest, wantEnabled: true},
		{name: "empty enabled rejected", ring: armedRing, target: "/v1/system/perf?enabled=", wantCode: http.StatusBadRequest, wantEnabled: true},
		{name: "unparseable enabled rejected", ring: armedRing, target: "/v1/system/perf?enabled=yes-please", wantCode: http.StatusBadRequest, wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ring := tt.ring()

			rec := doPerf(t, ring, http.MethodPost, tt.target)

			require.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantEnabled, ring.Enabled())
			assert.Equal(t, tt.wantCleared, len(ring.Snapshot()) == 0)
		})
	}
}
