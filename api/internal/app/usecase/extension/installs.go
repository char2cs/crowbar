package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Installs interface {
	List(
		ctx context.Context,
	) (
		views []model.ExtensionView,
		err error,
	)
	Install(
		ctx context.Context,
		path string,
	) (
		view model.ExtensionView,
		err error,
	)
	Uninstall(
		ctx context.Context,
		id string,
	) error
}
