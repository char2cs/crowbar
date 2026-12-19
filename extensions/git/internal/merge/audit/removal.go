package audit

type Removal string

const (
	RemovalForced Removal = "forced"
	RemovalPlain  Removal = "plain"
)
