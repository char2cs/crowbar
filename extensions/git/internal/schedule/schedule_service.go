package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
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
	return &scheduleService{
		placement: place.New(deps, pulls),
		cleaner:   cleanup.New(deps),
		origin:    origin.New(deps),
		pulls:     pulls,
	}
}

func (s *scheduleService) SpaceOpened(space string) error {
	return s.origin.SpaceOpened(space)
}
