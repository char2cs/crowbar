package ceiling

import "time"

const (
	MaxCPUPerExport = 150 * time.Second

	CallWallClock    = 35 * time.Minute
	MigrateWallClock = 10 * time.Minute

	SlotBudget   = 150 * time.Millisecond
	SlotHardStop = 2 * time.Second

	InteropChainDepth = 4

	EmitsPerSecond = 100
)
