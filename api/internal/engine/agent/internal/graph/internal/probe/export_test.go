package probe

import "context"

const ProbeSlotLimit = maxProbeProcesses

func NewProbeSlots() interface {
	Acquire(ctx context.Context) (release func(), err error)
} {
	return newProbeSlots()
}
