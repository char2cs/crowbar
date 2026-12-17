package wacogo

import "time"

type BudgetClock interface {
	Now() time.Time
	AfterFunc(delay time.Duration, fire func()) BudgetTimer
	ThreadCPU() (cpu ThreadCPU, err error)
}

type ThreadCPU interface {
	Used() (used time.Duration, err error)
}
