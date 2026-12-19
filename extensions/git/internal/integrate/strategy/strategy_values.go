package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Values struct {
	Strategy lock.Strategy `json:"strategy"`
}
