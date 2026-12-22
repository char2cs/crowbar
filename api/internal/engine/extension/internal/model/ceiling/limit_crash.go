package ceiling

import "time"

const (
	CrashBackoffFirst  = 1 * time.Second
	CrashBackoffSecond = 5 * time.Second
	CrashBackoffThird  = 30 * time.Second

	CrashLimit  = 3
	CrashWindow = 10 * time.Minute
)
