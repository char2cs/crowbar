package space

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	reader Reader,
	creator Creator,
	editor Editor,
	icons Icons,
	remover Remover,
	opener *Opener,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("space repository: %w", err)
	}
	repo := spaces{store: rows, commands: command.New(rows)}
	return repo, repo, repo, repo, repo, &Opener{store: rows}, nil
}
