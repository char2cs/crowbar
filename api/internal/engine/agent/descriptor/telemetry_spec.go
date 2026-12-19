package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type TelemetrySpec = spec.TelemetrySpec

const (
	FactContextCapacityTokens = spec.FactContextCapacityTokens
	FactContextUsedTokens     = spec.FactContextUsedTokens
	FactContextUsedPercent    = spec.FactContextUsedPercent
	FactContextRemainPercent  = spec.FactContextRemainPercent
	FactCostTotalUSD          = spec.FactCostTotalUSD
	FactCostAPIDurationMS     = spec.FactCostAPIDurationMS
	FactModelID               = spec.FactModelID
	FactModelDisplayName      = spec.FactModelDisplayName
)
