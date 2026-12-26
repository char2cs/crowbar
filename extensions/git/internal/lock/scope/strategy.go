package scope

type Strategy string

const (
	StrategyMerge  Strategy = "merge"
	StrategySquash Strategy = "squash"
	StrategyRebase Strategy = "rebase"
)

func (s Strategy) Valid() bool {
	return s == StrategyMerge || s == StrategySquash || s == StrategyRebase
}
