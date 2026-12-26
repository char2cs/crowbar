package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

type Icons struct {
	writer *command.Writer
}

func NewIcons(
	writer *command.Writer,
) *Icons {
	return &Icons{writer: writer}
}

func (e *Icons) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	return e.writer.StoreIcon(image)
}
