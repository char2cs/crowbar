package stream

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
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
	snap ReadSnapshot,
	err error,
) {
	read, err := s.tree.Tree(ctx, space)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("stream: space %s tree: %w", space, err)
	}
	for _, view := range read.Tree.Folders {
		frame, err := entityFrame(string(wire.KindFolder), view.ID, view)
		if err != nil {
			return ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	for _, view := range read.Tree.Threads {
		frame, err := s.threadFrame(ctx, view)
		if err != nil {
			return ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = ReadCursor{folderSource: read.Offsets.Folders, threadSource: read.Offsets.Threads}
	return snap, nil
}

func (s *SourceSpace) FolderUpserted(
	seq int64,
	view model.FolderView,
) (
	delta ReadDelta,
	err error,
) {
	frame, err := entityFrame(string(wire.KindFolder), view.ID, view)
	if err != nil {
		return ReadDelta{}, err
	}
	return ReadDelta{Source: folderSource, Seq: seq, Frame: frame}, nil
}

func (s *SourceSpace) FolderRemoved(
	seq int64,
	id string,
) (
	delta ReadDelta,
) {
	return ReadDelta{Source: folderSource, Seq: seq, Frame: goneFrame(string(wire.KindFolder), id)}
}

func (s *SourceSpace) ThreadPlaced(
	ctx context.Context,
	seq int64,
	view model.TreeThreadView,
) (
	delta ReadDelta,
	err error,
) {
	frame, err := s.threadFrame(ctx, view)
	if err != nil {
		return ReadDelta{}, err
	}
	return ReadDelta{Source: threadSource, Seq: seq, Frame: frame}, nil
}

func (s *SourceSpace) ThreadRemoved(
	seq int64,
	id string,
) (
	delta ReadDelta,
) {
	return ReadDelta{Source: threadSource, Seq: seq, Frame: goneFrame(SpaceThreadKind, id)}
}

func (s *SourceSpace) Signalled(
	fact event.Fact,
) (
	delta ReadDelta,
) {
	return ReadDelta{Frame: wire.Frame{
		T:    wire.FrameSignal,
		Kind: string(fact.Name),
		ID:   fact.Target,
		Data: fact.Payload,
	}}
}

func entityFrame(
	kind string,
	id string,
	view any,
) (
	frame wire.Frame,
	err error,
) {
	data, err := json.Marshal(view)
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: encode %s %s: %w", kind, id, err)
	}
	return wire.Frame{T: wire.FrameEntity, Kind: kind, ID: id, Data: data}, nil
}

func goneFrame(
	kind string,
	id string,
) (
	frame wire.Frame,
) {
	return wire.Frame{T: wire.FrameEntity, Kind: kind, ID: id, Gone: true}
}
