package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
)

type lockService struct {
	keeper.Keeper
	check.Gate
	toggle.Locker
}
