package wacogo

import "time"

type BudgetTimer interface {
	Stop() (wasActive bool)
	Reset(delay time.Duration) (wasActive bool)
}
