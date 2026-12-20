package creation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type createService struct {
	creator repospace.Creator
	roots   Roots
}

func (s *createService) Create(
	ctx context.Context,
	id string,
	name string,
	root string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	trimmed, err := spaceargument.RequireName(name)
	if err != nil {
		return space.Space{}, err
	}
	if err := s.requireRoot(root); err != nil {
		return space.Space{}, err
	}
	created, err := s.creator.Create(ctx, id, trimmed, root)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: create %s: %w", id, err)
	}
	return created, nil
}

func (s *createService) requireRoot(
	root string,
) error {
	if !filepath.IsAbs(root) {
		return ErrRootNotAbsolute
	}
	_, err := s.roots.Stat(root)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrFolderNotFound
	}
	if err != nil {
		return fmt.Errorf("usecase/space: stat root %s: %w", root, err)
	}
	return nil
}

func New(
	creator repospace.Creator,
	roots Roots,
) Creator {
	return &createService{creator: creator, roots: roots}
}
