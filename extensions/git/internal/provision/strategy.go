package provision

type strategy int

const (
	strategyCreate strategy = iota
	strategyConverge
	strategyExisting
)
