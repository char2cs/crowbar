package partition

type Outcome int

const (
	Acknowledged Outcome = iota
	Failed
)
