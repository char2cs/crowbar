package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type profilesAccess struct {
	engine ProfileReader
}

func NewProfiles(
	engine ProfileReader,
) Profiles {
	return profilesAccess{engine: engine}
}

func (p profilesAccess) List(
	ctx context.Context,
) (
	[]model.TerminalProfileView,
	error,
) {
	profiles, err := p.engine.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	return model.TerminalProfileViewsOf(profiles), nil
}

func (p profilesAccess) Profile(
	ctx context.Context,
	id string,
) (
	model.TerminalProfileView,
	error,
) {
	profile, err := p.engine.GetProfile(ctx, id)
	if err != nil {
		return model.TerminalProfileView{}, err
	}
	return model.TerminalProfileViewOf(profile), nil
}
