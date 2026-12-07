package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type ProfileWriter interface {
	CreateProfile(
		ctx context.Context,
		profile workbench.Profile,
	) (
		workbench.Profile,
		error,
	)
	UpdateProfile(
		ctx context.Context,
		profile workbench.Profile,
	) (
		workbench.Profile,
		error,
	)
	DeleteProfile(
		ctx context.Context,
		id string,
	) error
}
