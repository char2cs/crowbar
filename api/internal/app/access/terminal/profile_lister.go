package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type ProfileLister interface {
	ListProfiles(
		ctx context.Context,
	) (
		[]workbench.Profile,
		error,
	)
}
