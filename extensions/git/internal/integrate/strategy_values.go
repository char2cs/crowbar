package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type strategyValues struct {
	Strategy lock.Strategy `json:"strategy"`
}
