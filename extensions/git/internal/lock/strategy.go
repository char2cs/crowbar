package lock

type Strategy string

const (
	StrategyMerge  Strategy = "merge"
	StrategySquash Strategy = "squash"
	StrategyRebase Strategy = "rebase"
)

func (s Strategy) valid() bool {
	return s == StrategyMerge || s == StrategySquash || s == StrategyRebase
}
