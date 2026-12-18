package space

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const (
	SpaceThreadKind = "thread"

	folderSource = "folder"
	threadSource = "agents"
)

type SourceSpace struct {
	tree    SourceSpaceTree
	threads SourceSpaceThreads
}

func NewSourceSpace(
	tree SourceSpaceTree,
	threads SourceSpaceThreads,
) *SourceSpace {
	return &SourceSpace{tree: tree, threads: threads}
}

func (s *SourceSpace) Read(
	ctx context.Context,
	space string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	snapshot, err := s.tree.Tree(ctx, space)
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: space %s tree: %w", space, err)
	}
	for _, view := range snapshot.Tree.Folders {
		frame, err := EntityFrame(string(event.KindFolder), view.ID, view)
		if err != nil {
			return read.ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	for _, view := range snapshot.Tree.Threads {
		frame, err := s.threadFrame(ctx, view)
		if err != nil {
			return read.ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = read.ReadCursor{folderSource: snapshot.Offsets.Folders, threadSource: snapshot.Offsets.Threads}
	return snap, nil
}

func (s *SourceSpace) FolderUpserted(
	seq int64,
	view model.FolderView,
) (
	delta read.ReadDelta,
	err error,
) {
	frame, err := EntityFrame(string(event.KindFolder), view.ID, view)
	if err != nil {
		return read.ReadDelta{}, err
	}
	return read.ReadDelta{Source: folderSource, Seq: seq, Frame: frame}, nil
}

func (s *SourceSpace) FolderRemoved(
	seq int64,
	id string,
) (
	delta read.ReadDelta,
) {
	return read.ReadDelta{Source: folderSource, Seq: seq, Frame: goneFrame(string(event.KindFolder), id)}
}

func (s *SourceSpace) ThreadPlaced(
	ctx context.Context,
	seq int64,
	view model.TreeThreadView,
) (
	delta read.ReadDelta,
	err error,
) {
	frame, err := s.threadFrame(ctx, view)
	if err != nil {
		return read.ReadDelta{}, err
	}
	return read.ReadDelta{Source: threadSource, Seq: seq, Frame: frame}, nil
}

func (s *SourceSpace) ThreadRemoved(
	seq int64,
	id string,
) (
	delta read.ReadDelta,
) {
	return read.ReadDelta{Source: threadSource, Seq: seq, Frame: goneFrame(SpaceThreadKind, id)}
}

func (s *SourceSpace) Signalled(
	fact event.Fact,
) (
	delta read.ReadDelta,
) {
	return read.ReadDelta{Frame: event.Frame{
		T:    event.FrameSignal,
		Kind: string(fact.Name),
		ID:   fact.Target,
		Data: fact.Payload,
	}}
}

func EntityFrame(
	kind string,
	id string,
	view any,
) (
	frame event.Frame,
	err error,
) {
	data, err := json.Marshal(view)
	if err != nil {
		return event.Frame{}, fmt.Errorf("stream: encode %s %s: %w", kind, id, err)
	}
	return event.Frame{T: event.FrameEntity, Kind: kind, ID: id, Data: data}, nil
}

func goneFrame(
	kind string,
	id string,
) (
	frame event.Frame,
) {
	return event.Frame{T: event.FrameEntity, Kind: kind, ID: id, Gone: true}
}
