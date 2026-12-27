package ceiling

import "time"

const (
	DefaultInstanceMemory  = 64 * Mib
	MaxInstanceMemory      = 256 * Mib
	GlobalMemoryBudget     = 512 * Mib
	InstanceAdmissionBytes = 2 * Mib

	SlotLaneInstances       = 1
	UserLaneInstances       = 1
	BackgroundLaneInstances = 1
	MaxInstances            = 4
	MaxUserAndBackground    = 3
	MaxInstancesPerKind     = 2

	UserLaneWait = 150 * time.Millisecond
	IdleUnload   = 2 * time.Minute

	MinScheduleInterval = time.Minute
)
