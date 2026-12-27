package schedule

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type scheduleService struct {
	placement place.Handler
	cleaner   cleanup.Cleaner
	origin    origin.Syncer
	pulls     pull.Poller
}

func New(deps port.Deps) Service {
	pulls := pull.New(deps)
	seats := seat.New(deps.Threads, deps.Folders)
	return &scheduleService{
		placement: place.New(deps, seats, pulls),
		cleaner:   cleanup.New(deps),
		origin:    origin.New(deps, seats),
		pulls:     pulls,
	}
}

func (s *scheduleService) SpaceOpened(space string) error {
	return errors.Join(s.origin.CatchUpAll(space), s.pulls.SweepAll(space))
}
