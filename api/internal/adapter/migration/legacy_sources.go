package migration

import (
	"context"
	"fmt"
)

type LegacySources struct {
	Records    LegacyRecords
	Placements LegacyPlacements
	Folders    LegacyFolders
}

func ReadLegacy(
	ctx context.Context,
	src LegacySources,
) (
	snapshot LegacySnapshot,
	err error,
) {
	home, err := readHome(ctx, src)
	if err != nil {
		return LegacySnapshot{}, err
	}
	return Classify(home), nil
}

func readHome(
	ctx context.Context,
	src LegacySources,
) (
	home LegacyHome,
	err error,
) {
	if home.Projects, err = src.Records.Projects(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy projects: %w", err)
	}
	if home.Workspaces, err = src.Records.Workspaces(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy workspaces: %w", err)
	}
	if home.Repos, err = src.Records.Repos(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy repos: %w", err)
	}
	if home.Chats, home.UnreadChats, err = src.Placements.Chats(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy chats: %w", err)
	}
	if home.Nodes, err = src.Placements.Nodes(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy nodes: %w", err)
	}
	if home.Folders, err = src.Folders.Folders(ctx); err != nil {
		return LegacyHome{}, fmt.Errorf("migration: legacy folders: %w", err)
	}
	return home, nil
}
