package migration

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type spaceStep struct {
	source      SpaceSource
	destination SpaceDestination
}

func SpacesImpl(
	source SpaceSource,
	destination SpaceDestination,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: spaceStep{source: source, destination: destination}.apply}
}

func (s spaceStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: spaces: read legacy store: %w", err)
	}
	items, err := planSpaces(snapshot)
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: spaces: open destination: %w", err)
	}
	defer closeSpaceSession(session, &err)
	return nil, writeSpaceItems(ctx, session, cp, items)
}

func writeSpaceItems(
	ctx context.Context,
	session SpaceSession,
	cp *migrate.Checkpoints,
	items []spaceItem,
) error {
	for _, item := range items {
		if err := writeSpaceItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writeSpaceItem(
	ctx context.Context,
	session SpaceSession,
	cp *migrate.Checkpoints,
	item spaceItem,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if err := putSpaceItem(ctx, session, item); err != nil {
		return fmt.Errorf("migration: spaces: write %s: %w", item.key, err)
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: spaces: checkpoint %s: %w", item.key, err)
	}
	return nil
}

func putSpaceItem(
	ctx context.Context,
	session SpaceSession,
	item spaceItem,
) error {
	if item.put == nil {
		return nil
	}
	return item.put(ctx, session)
}

func planSpaces(
	snapshot LegacySnapshot,
) (
	items []spaceItem,
	err error,
) {
	repos := outsideRepos(snapshot)
	outside := map[string]domain.Repository{}
	spaces := []string{}
	for _, p := range snapshot.Home.Projects {
		spaces = append(spaces, p.ID)
	}
	for _, r := range repos {
		outside[r.ID] = r
		spaces = append(spaces, r.ID)
	}
	folders, err := folderItems(snapshot, outside, spaces)
	if err != nil {
		return nil, err
	}
	return append(spaceItems(snapshot, repos), folders...), nil
}

func closeSpaceSession(
	session SpaceSession,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
