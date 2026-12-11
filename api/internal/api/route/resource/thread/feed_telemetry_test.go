package thread_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestTelemetry(t *testing.T) {
	used := 42.5
	tests := []struct {
		name       string
		found      bool
		report     model.ThreadTelemetryView
		wantStatus int
		wantBody   string
	}{
		{"answers the provider report", true, model.ThreadTelemetryView{
			ObservedAt: time.Unix(0, 0).UTC(),
			Source:     "statusline",
			Context:    &model.ThreadContextUsageView{UsedPercent: &used},
		}, http.StatusOK, `"usedPercent":42.5`},
		{"carries cost when reported", true, model.ThreadTelemetryView{
			Source: "statusline",
			Cost:   &model.ThreadSessionCostView{TotalUSD: &used},
		}, http.StatusOK, `"totalUsd":42.5`},
		{"no report is no content", false, model.ThreadTelemetryView{}, http.StatusNoContent, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			artifacts := &fakeArtifacts{found: tt.found, report: tt.report}
			engine := feedEngine(t, &fakeFeeds{}, artifacts, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/telemetry", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
