package wacogo

type MemoryStats struct {
	Limit     uint64
	Used      uint64
	Instances int
	Unmaps    uint64
}
