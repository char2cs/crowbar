package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

type lockService struct {
	keeper.Keeper
	check.Gate
	toggle.Locker
}
