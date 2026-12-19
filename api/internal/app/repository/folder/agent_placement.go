package folder

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type AgentPlacement struct {
	repo *Repository
}

func NewAgentPlacement(
	repo *Repository,
) *AgentPlacement {
	return &AgentPlacement{repo: repo}
}

func (p *AgentPlacement) Place(
	ctx context.Context,
	space string,
	thread thread.ID,
	placement domainfolder.Placement,
) error {
	return p.repo.Place(ctx, space, thread, placement, idle(nil))
}

func (p *AgentPlacement) Path(
	ctx context.Context,
	folderID string,
) (
	path string,
	err error,
) {
	held, err := p.repo.lookup().ofFolder(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("folder repository: path of %s: %w", folderID, err)
	}
	return held.Tree.PathOf(folderID), nil
}

func (p *AgentPlacement) State(
	ctx context.Context,
	folderID string,
) (
	state domainfolder.State,
	err error,
) {
	held, err := p.repo.lookup().ofFolder(ctx, folderID)
	if err != nil {
		return domainfolder.State{}, fmt.Errorf("folder repository: state of %s: %w", folderID, err)
	}
	stored, found := held.Tree.Folder(folderID)
	if !found {
		return domainfolder.State{}, fmt.Errorf("folder repository: state of %s: %w", folderID, ErrUnknownFolder)
	}
	return stored.State, nil
}

func (p *AgentPlacement) Owner(
	ctx context.Context,
	folderID string,
) (
	owner string,
	err error,
) {
	held, err := p.repo.lookup().ofFolder(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("folder repository: owner of %s: %w", folderID, err)
	}
	stored, found := held.Tree.Folder(folderID)
	if !found {
		return "", fmt.Errorf("folder repository: owner of %s: %w", folderID, ErrUnknownFolder)
	}
	if stored.Owner().IsUser() {
		return "", nil
	}
	return stored.Owner().String(), nil
}
