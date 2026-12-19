package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
)

type Service struct {
	*keeper.Session
	*check.Checker
	*toggle.Locker
}

func New(deps keeper.Deps) *Service {
	session := keeper.NewSession(deps)
	return &Service{
		Session: session,
		Checker: &check.Checker{Session: session},
		Locker:  &toggle.Locker{Session: session},
	}
}
