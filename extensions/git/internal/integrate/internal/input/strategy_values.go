package input

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type StrategyValues struct {
	Strategy scope.Strategy `json:"strategy"`
}
