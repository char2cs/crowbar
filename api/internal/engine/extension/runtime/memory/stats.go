package memory

type Stats struct {
	Limit     uint64
	Used      uint64
	Instances int
	Unmaps    uint64
}
