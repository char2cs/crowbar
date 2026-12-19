package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spawn"
)

type Service struct {
	*spawn.Creator
	*preview.Slotter
}

func New(deps setup.Deps) *Service {
	builder := &craft.Builder{Session: setup.NewSession(deps)}
	return &Service{
		Creator: &spawn.Creator{Retrier: &retry.Retrier{Executor: &perform.Executor{Builder: builder}}},
		Slotter: &preview.Slotter{Builder: builder},
	}
}
