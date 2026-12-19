package plan

type Duty int

const (
	DutyNone Duty = iota
	DutyConvert
	DutyCatchUp
)
