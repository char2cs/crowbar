package space

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) Create(
	ctx context.Context,
	id string,
	name string,
	root string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	trimmed, err := requireName(name)
	if err != nil {
		return space.Space{}, err
	}
	if err := u.requireRoot(root); err != nil {
		return space.Space{}, err
	}
	created, err := u.creator.Create(ctx, id, trimmed, root)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: create %s: %w", id, err)
	}
	return created, nil
}

func (u *usecase) requireRoot(
	root string,
) error {
	if !filepath.IsAbs(root) {
		return ErrRootNotAbsolute
	}
	_, err := u.roots.Stat(root)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrFolderNotFound
	}
	if err != nil {
		return fmt.Errorf("usecase/space: stat root %s: %w", root, err)
	}
	return nil
}
