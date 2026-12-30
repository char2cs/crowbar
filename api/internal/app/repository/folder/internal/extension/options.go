package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
)

type Options struct {
	writer *command.Writer
}

func NewOptions(
	writer *command.Writer,
) *Options {
	return &Options{writer: writer}
}

func (e *Options) SetOptions(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key domainfolder.Key,
	options option.Options,
) error {
	_, err := e.writer.SetOptions(ctx, commandowner.SetOptions{
		Space:   spaceID,
		Owner:   domainfolder.ExtensionOwner(owner),
		Key:     string(key),
		Options: options,
	})
	if err != nil {
		return fmt.Errorf("folder repository: set options of %s: %w", key, err)
	}
	return nil
}
