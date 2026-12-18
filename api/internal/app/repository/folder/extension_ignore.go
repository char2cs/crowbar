package folder

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ExtensionIgnore struct {
	repo *Repository
}

func NewExtensionIgnore(
	repo *Repository,
) *ExtensionIgnore {
	return &ExtensionIgnore{repo: repo}
}

func (e *ExtensionIgnore) SetIgnorePatterns(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
	key domainfolder.Key,
	patterns []string,
) error {
	held, err := e.repo.rows.Get(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, found := held.Tree.Owned(extensionOwner, key)
	if !found {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, ErrUnknownFolder)
	}
	_, err = e.repo.SetIgnorePatterns(ctx, ignore.IgnoreSet{
		Space:    spaceID,
		Owner:    extensionOwner,
		ID:       stored.ID,
		Patterns: patterns,
		Paths:    granted(true),
	})
	return err
}
