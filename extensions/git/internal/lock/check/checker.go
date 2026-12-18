package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

type Checker struct {
	*keeper.Session
}
