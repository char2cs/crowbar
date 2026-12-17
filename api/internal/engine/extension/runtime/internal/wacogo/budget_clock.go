package wacogo

import "time"

type BudgetClock interface {
	Now() time.Time
	AfterFunc(delay time.Duration, fire func()) BudgetTimer
	ThreadCPU() ThreadCPU
}

type ThreadCPU interface {
	Used() (used time.Duration)
}
