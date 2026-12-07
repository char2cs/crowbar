package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type profilesAccess struct {
	engine ProfileLister
}

func NewProfiles(
	engine ProfileLister,
) Profiles {
	return profilesAccess{engine: engine}
}

func (p profilesAccess) List(
	ctx context.Context,
) (
	[]workbench.Profile,
	error,
) {
	return p.engine.ListProfiles(ctx)
}
