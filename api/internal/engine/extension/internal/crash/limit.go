package crash

type Limit string

const (
	LimitNone      Limit = ""
	LimitCPU       Limit = "cpu"
	LimitWallClock Limit = "wall-clock"
)
