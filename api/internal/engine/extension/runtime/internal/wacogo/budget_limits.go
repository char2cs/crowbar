package wacogo

import "time"

type BudgetLimits struct {
	CPU  time.Duration
	Wall time.Duration
}
