package trial

type strategy int

const (
	StrategyCreate strategy = iota
	StrategyConverge
	StrategyExisting
)
