package extension

import (
	"context"
	"fmt"
	"slices"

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
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, found, err := e.look.OwnedFolder(ctx, spaceID, extensionOwner, key)
	if err != nil {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, err)
	}
	if !found {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, store.ErrUnknownFolder)
	}
	current, err := e.look.IgnorePatternsOf(ctx, stored.ID)
	if err != nil {
		return fmt.Errorf("folder repository: set ignore patterns of %s: %w", key, err)
	}
	if slices.Equal(current, patterns) {
		return nil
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
