package spec

const (
	FactContextCapacityTokens = "context.capacity_tokens"
	FactContextUsedTokens     = "context.used_tokens"
	FactContextUsedPercent    = "context.used_percent"
	FactContextRemainPercent  = "context.remaining_percent"

	FactCostTotalUSD      = "cost.total_usd"
	FactCostAPIDurationMS = "cost.api_duration_ms"

	FactModelID          = "model.id"
	FactModelDisplayName = "model.display_name"
)

type TelemetrySpec struct {
	Callback *TelemetryCallbackSpec `yaml:"callback"`
	Probe    *TelemetryProbeSpec    `yaml:"probe"`
}
