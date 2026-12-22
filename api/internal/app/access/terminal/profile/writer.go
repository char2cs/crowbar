package profile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Writer interface {
	CreateProfile(
		ctx context.Context,
		profile terminal.Profile,
	) (
		terminal.Profile,
		error,
	)
	UpdateProfile(
		ctx context.Context,
		profile terminal.Profile,
	) (
		terminal.Profile,
		error,
	)
	DeleteProfile(
		ctx context.Context,
		id string,
	) error
}
