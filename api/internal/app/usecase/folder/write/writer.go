package write

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
)

type Writer interface {
	Create(
		ctx context.Context,
		in CreateInput,
	) (
		created model.FolderView,
		err error,
	)
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) error
	ChangeIcon(
		ctx context.Context,
		space string,
		id string,
		choice icon.IconChoice,
	) error
}
