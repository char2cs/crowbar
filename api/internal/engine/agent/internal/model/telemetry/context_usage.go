package telemetry

type ContextUsage struct {
	CapacityTokens   *int
	UsedTokens       *int
	UsedPercent      *float64
	RemainingPercent *float64
}
