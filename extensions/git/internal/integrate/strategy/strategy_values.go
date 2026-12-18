package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Values struct {
	Strategy scope.Strategy `json:"strategy"`
}
