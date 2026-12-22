package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

type Profiles interface {
	List(
		ctx context.Context,
	) (
		[]terminalview.ProfileView,
		error,
	)
	Profile(
		ctx context.Context,
		id string,
	) (
		terminalview.ProfileView,
		error,
	)
}
