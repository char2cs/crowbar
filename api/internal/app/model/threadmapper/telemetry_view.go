package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model/telemetryview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TelemetryView(
	report agent.Telemetry,
) (
	view telemetryview.View,
) {
	view = telemetryview.View{ObservedAt: report.ObservedAt, Source: report.Source}
	if c := report.Context; c != nil {
		view.Context = &telemetryview.ContextUsageView{
			CapacityTokens:   c.CapacityTokens,
			UsedTokens:       c.UsedTokens,
			UsedPercent:      c.UsedPercent,
			RemainingPercent: c.RemainingPercent,
		}
	}
	for _, w := range report.RateLimits {
		view.RateLimits = append(view.RateLimits, telemetryview.RateLimitView{
			ID:          w.ID,
			Label:       w.Label,
			UsedPercent: w.UsedPercent,
			ResetsAt:    w.ResetsAt,
		})
	}
	if c := report.Cost; c != nil {
		view.Cost = &telemetryview.SessionCostView{TotalUSD: c.TotalUSD, APIDurationMS: c.APIDurationMS}
	}
	if m := report.Model; m != nil {
		view.Model = &telemetryview.ModelIdentityView{ID: m.ID, DisplayName: m.DisplayName}
	}
	return view
}
