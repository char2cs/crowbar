package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
)

type Locker struct {
	*keeper.Session
}
