package model

import "time"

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
