package perform

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

type Executor interface {
	Execute(a trial.Attempt) error
}
