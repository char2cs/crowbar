package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Placement struct {
	writer *command.Writer
	look   store.Lookup
}

func NewPlacement(
	writer *command.Writer,
	look store.Lookup,
) *Placement {
	return &Placement{writer: writer, look: look}
}

func (p *Placement) Place(
	ctx context.Context,
	space string,
	thread domainthread.ID,
	placement domainfolder.Placement,
) error {
	return p.writer.Place(ctx, space, thread, placement, trust.Idle(nil))
}

func (p *Placement) Put(
	ctx context.Context,
	space string,
	thread domainthread.ID,
	placement domainfolder.Placement,
) error {
	return p.writer.Put(ctx, space, thread, placement, trust.Idle(nil))
}

func (p *Placement) Path(
	ctx context.Context,
	folderID string,
) (
	path string,
	err error,
) {
	held, err := p.look.OfFolder(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("folder repository: path of %s: %w", folderID, err)
	}
	return held.Tree.PathOf(folderID), nil
}

func (p *Placement) State(
	ctx context.Context,
	folderID string,
) (
	state domainfolder.State,
	err error,
) {
	held, err := p.look.OfFolder(ctx, folderID)
	if err != nil {
		return domainfolder.State{}, fmt.Errorf("folder repository: state of %s: %w", folderID, err)
	}
	stored, found := held.Tree.Folder(folderID)
	if !found {
		return domainfolder.State{}, fmt.Errorf("folder repository: state of %s: %w", folderID, store.ErrUnknownFolder)
	}
	return stored.State, nil
}

func (p *Placement) Owner(
	ctx context.Context,
	folderID string,
) (
	owner string,
	err error,
) {
	held, err := p.look.OfFolder(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("folder repository: owner of %s: %w", folderID, err)
	}
	stored, found := held.Tree.Folder(folderID)
	if !found {
		return "", fmt.Errorf("folder repository: owner of %s: %w", folderID, store.ErrUnknownFolder)
	}
	if stored.Owner().IsUser() {
		return "", nil
	}
	return stored.Owner().String(), nil
}
