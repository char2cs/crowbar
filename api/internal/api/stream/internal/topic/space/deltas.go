package space

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type deltas struct {
	source *Source
	tree   Tree
}

func NewDeltas(
	source *Source,
	tree Tree,
) join.Deltas {
	return &deltas{source: source, tree: tree}
}

func (s *deltas) Deltas(
	ctx context.Context,
	scope subscription.Scope,
	fact event.Fact,
) (
	deltas []topic.Delta,
	err error,
) {
	switch {
	case fact.Name.IsSignal():
		return []topic.Delta{s.source.Signalled(fact)}, nil
	case fact.Name == event.FolderDeleted:
		return []topic.Delta{s.source.FolderRemoved(fact.Seq, fact.Target)}, nil
	case fact.Name == event.ThreadDeleted:
		return []topic.Delta{s.source.ThreadRemoved(fact)}, nil
	case fact.Name == event.FolderCreated || fact.Name == event.FolderChanged:
		return s.folder(ctx, scope, fact)
	case slices.Contains(threadUpserts(), fact.Name):
		return s.thread(ctx, scope, fact)
	case !fact.Name.IsEngine() && fact.Target != "":
		return s.emitted(fact)
	}
	return nil, nil
}

func (s *deltas) folder(
	ctx context.Context,
	scope subscription.Scope,
	fact event.Fact,
) (
	deltas []topic.Delta,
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
		return []topic.Delta{delta}, nil
	}
	return []topic.Delta{s.source.FolderRemoved(fact.Seq, fact.Target)}, nil
}

func (s *deltas) thread(
	ctx context.Context,
	scope subscription.Scope,
	fact event.Fact,
) (
	deltas []topic.Delta,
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
		delta, err := s.source.ThreadPlaced(ctx, fact, view)
		if err != nil {
			return nil, err
		}
		return []topic.Delta{delta}, nil
	}
	return []topic.Delta{s.source.ThreadRemoved(fact)}, nil
}

func (s *deltas) emitted(
	fact event.Fact,
) (
	deltas []topic.Delta,
	err error,
) {
	delta, err := s.source.Emitted(fact)
	if err != nil {
		return nil, err
	}
	return []topic.Delta{delta}, nil
}

func threadUpserts() []event.Name {
	return []event.Name{event.ThreadCreated, event.ThreadChanged, event.ThreadMoved, event.ThreadPlaced}
}
