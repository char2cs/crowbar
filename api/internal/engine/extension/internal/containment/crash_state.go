package containment

type CrashState string

const (
	CrashStateHealthy CrashState = "healthy"
	CrashStateBackoff CrashState = "backoff"
	CrashStateCrashed CrashState = "crashed"
)
