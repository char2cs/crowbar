package terminal

import "time"

const (
	defaultSoftPerOwner    = 10
	defaultMaxSessions     = 100
	defaultMaxModelBytes   = int64(256) << 20
	defaultMaintenanceTick = 10 * time.Second
)

type Limits struct {
	SoftPerOwner    int
	MaxSessions     int
	MaxModelBytes   int64
	MaintenanceTick time.Duration
}

func DefaultLimits() Limits {
	return Limits{
		SoftPerOwner:    defaultSoftPerOwner,
		MaxSessions:     defaultMaxSessions,
		MaxModelBytes:   defaultMaxModelBytes,
		MaintenanceTick: defaultMaintenanceTick,
	}
}
