package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
)

type Service struct {
	*place.Placer
	*cleanup.Cleaner
	*origin.Syncer
	pulls *pull.Puller
}

func New(deps port.Deps) *Service {
	pulls := pull.New(deps)
	return &Service{
		Placer:  place.New(deps, pulls),
		Cleaner: cleanup.New(deps),
		Syncer:  origin.New(deps),
		pulls:   pulls,
	}
}
