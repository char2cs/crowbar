package frame

type Type string

const (
	Row     Type = "row"
	Ready   Type = "ready"
	Delta   Type = "delta"
	Live    Type = "live"
	Resync  Type = "resync"
	Deleted Type = "deleted"
	Failed  Type = "failed"
)
