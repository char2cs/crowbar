package profile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Reader interface {
	ListProfiles(
		ctx context.Context,
	) (
		[]terminal.Profile,
		error,
	)
	GetProfile(
		ctx context.Context,
		id string,
	) (
		terminal.Profile,
		error,
	)
}
