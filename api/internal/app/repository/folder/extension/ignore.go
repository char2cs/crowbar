package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Ignore struct {
	repo *folder.Repository
}

func NewIgnore(
	repo *folder.Repository,
) *Ignore {
	return &Ignore{repo: repo}
}

func (e *Ignore) SetIgnorePatterns(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key domainfolder.Key,
	patterns []string,
) error {
	held, err := e.repo.Lookup().OfSpace(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, found := held.Tree.Owned(extensionOwner, key)
	if !found {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, folder.ErrUnknownFolder)
	}
	_, err = e.repo.SetIgnorePatterns(ctx, ignore.IgnoreSet{
		Space:    spaceID,
		Owner:    extensionOwner,
		ID:       stored.ID,
		Patterns: patterns,
		Paths:    trust.Granted(true),
	})
	return err
}
