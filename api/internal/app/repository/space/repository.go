package space

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

type Repository struct {
	Reader   Reader
	Creator  Creator
	Editor   Editor
	Icons    Icons
	Remover  Remover
	Importer *command.Importer
	Opener   *store.Opener
}

func New(
	db *gorm.DB,
) (
	*Repository,
	error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, fmt.Errorf("space repository: %w", err)
	}
	repo := command.NewSpaces(rows, command.New(rows))
	return &Repository{
		Reader:   repo,
		Creator:  repo,
		Editor:   repo,
		Icons:    repo,
		Remover:  repo,
		Importer: command.NewImporter(rows),
		Opener:   store.NewOpener(rows),
	}, nil
}
