package ceiling

import (
	"time"
)

const (
	DefaultCPUPerExport = 2 * time.Second
	MaxCPUPerExport     = 10 * time.Second

	CallWallClock    = 35 * time.Minute
	MigrateWallClock = 10 * time.Minute

	SlotBudget   = 150 * time.Millisecond
	SlotHardStop = 2 * time.Second

	InteropChainDepth = 4

	EmitsPerSecond = 100
)

const (
	MaxToolsPerExtension = 32
	MaxToolIDLength      = 37
	MaxToolDescription   = 1 * kib
	MaxToolSchema        = 16 * kib
	MaxToolResult        = 1 * mib
	MaxHermesServers     = 16
)

const (
	CrashBackoffFirst  = 1 * time.Second
	CrashBackoffSecond = 5 * time.Second
	CrashBackoffThird  = 30 * time.Second

	CrashLimit  = 3
	CrashWindow = 10 * time.Minute
)

const (
	MaxDecorationsPerKind     = 2000
	MaxDecorationsPerFileKind = 2000
	MaxDecorationBytes        = 4 * kib

	MaxIgnorePatternsPerFolder = 1000
	MaxIgnorePatternBytes      = 1 * kib
	MaxIgnorePatternsBytes     = 64 * kib

	MaxOwnedFolders = 10000
	MaxFolderStyle  = 1 * kib
	MaxFolderIcon   = 2 * mib
	MaxStorageBytes = 64 * mib
	MaxPackageBytes = 32 * mib
	WarmWebviews    = 2
)

const (
	kib = 1 << 10
	mib = kib << 10
)

const (
	BacklogRetention    = 7 * 24 * time.Hour
	BacklogMaxFacts     = 10000
	DeliveryAttempts    = 5
	DeliveryRetryFirst  = 1 * time.Second
	DeliveryRetrySecond = 5 * time.Second
	DeliveryRetryThird  = 30 * time.Second
	DeliveryRetryFourth = 5 * time.Minute
)

const (
	DefaultInstanceMemory  = 64 * mib
	MaxInstanceMemory      = 256 * mib
	GlobalMemoryBudget     = 512 * mib
	InstanceAdmissionBytes = 2 * mib

	SlotLaneInstances       = 1
	UserLaneInstances       = 1
	BackgroundLaneInstances = 1
	MaxInstances            = 4
	MaxUserAndBackground    = 3

	UserLaneWait = 150 * time.Millisecond
	IdleUnload   = 2 * time.Minute

	MinScheduleInterval = time.Minute
)

const (
	ProcessesPerExtension = 4
	ProcessesTotal        = 16

	DefaultProcessTimeout = 10 * time.Minute
	MaxProcessTimeout     = 30 * time.Minute

	ProcessChildBuffer = 1 * mib
	ProcessCallOutput  = 8 * mib

	FSReadMax = 4 * mib

	DefaultFetchTimeout = 30 * time.Second
	MaxFetchTimeout     = 5 * time.Minute
	FetchBodyMax        = 16 * mib
)
