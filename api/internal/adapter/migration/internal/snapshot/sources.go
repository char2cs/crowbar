package snapshot

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Sources struct {
	Records    workspace.Records
	Placements placements.Placements
	Folders    placements.Folders
}

func Read(
	ctx context.Context,
	src Sources,
) (
	snapshot Snapshot,
	err error,
) {
	home, err := readHome(ctx, src)
	if err != nil {
		return Snapshot{}, err
	}
	return Classify(home), nil
}

func readHome(
	ctx context.Context,
	src Sources,
) (
	home Home,
	err error,
) {
	if home.Projects, err = src.Records.Projects(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy projects: %w", err)
	}
	if home.Workspaces, err = src.Records.Workspaces(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy workspaces: %w", err)
	}
	if home.Repos, err = src.Records.Repos(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy repos: %w", err)
	}
	if home.Chats, home.UnreadChats, err = src.Placements.Chats(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy chats: %w", err)
	}
	if home.Nodes, err = src.Placements.Nodes(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy nodes: %w", err)
	}
	if home.Folders, err = src.Folders.Folders(ctx); err != nil {
		return Home{}, fmt.Errorf("migration: legacy folders: %w", err)
	}
	return home, nil
}
