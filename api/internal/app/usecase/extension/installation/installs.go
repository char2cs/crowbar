package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

var ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "extension package path must be absolute")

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
