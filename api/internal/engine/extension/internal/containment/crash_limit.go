package containment

type CrashLimit string

const (
	CrashLimitNone      CrashLimit = ""
	CrashLimitCPU       CrashLimit = "cpu"
	CrashLimitWallClock CrashLimit = "wall-clock"
)
