package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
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
	[]terminalview.ProfileView,
	error,
) {
	profiles, err := p.engine.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	return profileViewsOf(profiles), nil
}

func (p profilesAccess) Profile(
	ctx context.Context,
	id string,
) (
	terminalview.ProfileView,
	error,
) {
	profile, err := p.engine.GetProfile(ctx, id)
	if err != nil {
		return terminalview.ProfileView{}, err
	}
	return profileViewOf(profile), nil
}
