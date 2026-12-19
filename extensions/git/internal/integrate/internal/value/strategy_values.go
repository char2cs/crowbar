package value

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type StrategyValues struct {
	Strategy lock.Strategy `json:"strategy"`
}
