package containment

import (
	"time"
)

type CrashState string

const (
	CrashStateHealthy CrashState = "healthy"
	CrashStateBackoff CrashState = "backoff"
	CrashStateCrashed CrashState = "crashed"
)

type CrashStatus struct {
	State    CrashState
	RetryAt  time.Time
	Counters CrashCounters
}

type CrashCounters struct {
	Calls     uint64
	Timeouts  uint64
	Crashes   uint64
	LastLimit CrashLimit
}

type CrashLimit string

const (
	CrashLimitNone      CrashLimit = ""
	CrashLimitCPU       CrashLimit = "cpu"
	CrashLimitWallClock CrashLimit = "wall-clock"
)
