package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type Icons struct {
	repo *folder.Repository
}

func NewIcons(
	repo *folder.Repository,
) *Icons {
	return &Icons{repo: repo}
}

func (e *Icons) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	return e.repo.StoreIcon(image)
}
