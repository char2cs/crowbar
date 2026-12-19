package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
)

type Checker struct {
	*keeper.Session
}
