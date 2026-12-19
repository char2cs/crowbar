package perform

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

type Executor interface {
	Execute(attempt trial.Attempt) error
}
