package migration

type chatledgerDuty int

const (
	dutyNone chatledgerDuty = iota
	dutyConvert
	dutyCatchUp
)
