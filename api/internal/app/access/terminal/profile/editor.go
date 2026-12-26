package profile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

type Editor interface {
	Create(
		ctx context.Context,
		profile terminalview.ProfileView,
	) (
		terminalview.ProfileView,
		error,
	)
	Update(
		ctx context.Context,
		profile terminalview.ProfileView,
	) (
		terminalview.ProfileView,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) error
}
