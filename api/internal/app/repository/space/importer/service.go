package importer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type importService struct {
	commands *command.Executor[store.Tx]
}

func (i *importService) Import(
	ctx context.Context,
	imported space.Space,
) error {
	return i.commands.Import(ctx, imported)
}
