package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Ignore struct {
	writer *command.Writer
	look   store.Lookup
}

func NewIgnore(
	writer *command.Writer,
	look store.Lookup,
) *Ignore {
	return &Ignore{writer: writer, look: look}
}

func (e *Ignore) SetIgnorePatterns(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key domainfolder.Key,
	patterns []string,
) error {
	held, err := e.look.OfSpace(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, found := held.Tree.Owned(extensionOwner, key)
	if !found {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, store.ErrUnknownFolder)
	}
	_, err = e.writer.SetIgnorePatterns(ctx, ignore.Set{
		Space:    spaceID,
		Owner:    extensionOwner,
		ID:       stored.ID,
		Patterns: patterns,
		Paths:    trust.Granted(true),
	})
	return err
}
