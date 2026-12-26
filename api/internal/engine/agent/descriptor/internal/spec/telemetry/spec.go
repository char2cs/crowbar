package telemetry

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

type Spec struct {
	Callback *CallbackSpec `yaml:"callback"`
	Probe    *ProbeSpec    `yaml:"probe"`
}
