package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
)

var (
	ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "extension package path must be absolute")
	ErrClientRequired  = problem.New(problem.InvalidArgument, "approving client is required")
)

type Installs interface {
	List(
		ctx context.Context,
	) (
		views []extensionview.View,
		err error,
	)
	Install(
		ctx context.Context,
		path string,
	) (
		view extensionview.View,
		err error,
	)
	Accept(
		ctx context.Context,
		id string,
		client string,
		reviewed string,
	) (
		view extensionview.View,
		err error,
	)
	Uninstall(
		ctx context.Context,
		id string,
	) (
		notice string,
		err error,
	)
}
