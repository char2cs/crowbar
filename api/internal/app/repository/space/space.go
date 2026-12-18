package space

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/spaces"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

func New(
	db *gorm.DB,
) (
	reader Reader,
	creator Creator,
	editor Editor,
	icons Icons,
	remover Remover,
	err error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, nil, nil, nil, nil, fmt.Errorf("space repository: %w", err)
	}
	repo := spaces.New(rows, command.New(rows))
	return repo, repo, repo, repo, repo, nil
}
