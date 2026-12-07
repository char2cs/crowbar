package process

type processLane int

const (
	laneBackground processLane = iota
	laneForeground
)
