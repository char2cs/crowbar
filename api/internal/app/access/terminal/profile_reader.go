package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type ProfileReader interface {
	ListProfiles(
		ctx context.Context,
	) (
		[]workbench.Profile,
		error,
	)
	GetProfile(
		ctx context.Context,
		id string,
	) (
		workbench.Profile,
		error,
	)
}
