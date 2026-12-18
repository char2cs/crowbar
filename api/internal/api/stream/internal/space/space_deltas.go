package space

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type SpaceDeltas struct {
	source *SourceSpace
	tree   SourceSpaceTree
}

func NewSpaceDeltas(
	source *SourceSpace,
	tree SourceSpaceTree,
) *SpaceDeltas {
	return &SpaceDeltas{source: source, tree: tree}
}

func (s *SpaceDeltas) Deltas(
	ctx context.Context,
	scope scope.Scope,
	fact event.Fact,
) (
	deltas []read.ReadDelta,
	err error,
) {
	switch {
	case fact.Name.IsSignal():
		return []read.ReadDelta{s.source.Signalled(fact)}, nil
	case fact.Name == event.FolderDeleted:
		return []read.ReadDelta{s.source.FolderRemoved(fact.Seq, fact.Target)}, nil
	case fact.Name == event.ThreadDeleted:
		return []read.ReadDelta{s.source.ThreadRemoved(fact.Seq, fact.Target)}, nil
	case fact.Name == event.FolderCreated || fact.Name == event.FolderChanged:
		return s.folder(ctx, scope, fact)
	case slices.Contains(threadUpserts(), fact.Name):
		return s.thread(ctx, scope, fact)
	}
	return nil, nil
}

func (s *SpaceDeltas) folder(
	ctx context.Context,
	scope scope.Scope,
	fact event.Fact,
) (
	deltas []read.ReadDelta,
	err error,
) {
	snapshot, err := s.tree.Tree(ctx, scope.Key)
	if err != nil {
		return nil, fmt.Errorf("stream: space %s tree: %w", scope.Key, err)
	}
	for _, view := range snapshot.Tree.Folders {
		if view.ID != fact.Target {
			continue
		}
		delta, err := s.source.FolderUpserted(fact.Seq, view)
		if err != nil {
			return nil, err
		}
		return []read.ReadDelta{delta}, nil
	}
	return []read.ReadDelta{s.source.FolderRemoved(fact.Seq, fact.Target)}, nil
}

func (s *SpaceDeltas) thread(
	ctx context.Context,
	scope scope.Scope,
	fact event.Fact,
) (
	deltas []read.ReadDelta,
	err error,
) {
	snapshot, err := s.tree.Tree(ctx, scope.Key)
	if err != nil {
		return nil, fmt.Errorf("stream: space %s tree: %w", scope.Key, err)
	}
	for _, view := range snapshot.Tree.Threads {
		if view.Thread != fact.Target {
			continue
		}
		delta, err := s.source.ThreadPlaced(ctx, fact.Seq, view)
		if err != nil {
			return nil, err
		}
		return []read.ReadDelta{delta}, nil
	}
	return []read.ReadDelta{s.source.ThreadRemoved(fact.Seq, fact.Target)}, nil
}

func threadUpserts() []event.Name {
	return []event.Name{event.ThreadCreated, event.ThreadChanged, event.ThreadMoved}
}
