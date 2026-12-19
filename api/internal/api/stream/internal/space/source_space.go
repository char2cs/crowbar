package space

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

const (
	ThreadKind = "thread"

	folderSource = "folder"
	threadSource = "agents"
)

type Source interface {
	read.Reader
	FolderUpserted(seq int64, view model.FolderView) (delta read.Delta, err error)
	FolderRemoved(seq int64, id string) (delta read.Delta)
	ThreadPlaced(ctx context.Context, seq int64, view model.TreeThreadView) (delta read.Delta, err error)
	ThreadRemoved(seq int64, id string) (delta read.Delta)
	Signalled(fact event.Fact) (delta read.Delta)
}

type source struct {
	tree    Tree
	threads Threads
}

func NewSource(
	tree Tree,
	threads Threads,
) Source {
	return &source{tree: tree, threads: threads}
}

func (s *source) Read(
	ctx context.Context,
	space string,
) (
	snap read.Snapshot,
	err error,
) {
	snapshot, err := s.tree.Tree(ctx, space)
	if err != nil {
		return read.Snapshot{}, fmt.Errorf("stream: space %s tree: %w", space, err)
	}
	for _, view := range snapshot.Tree.Folders {
		frame, err := EntityFrame(string(wire.KindFolder), view.ID, view)
		if err != nil {
			return read.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	for _, view := range snapshot.Tree.Threads {
		frame, err := s.threadFrame(ctx, view)
		if err != nil {
			return read.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = read.Cursor{folderSource: snapshot.Offsets.Folders, threadSource: snapshot.Offsets.Threads}
	return snap, nil
}

func (s *source) FolderUpserted(
	seq int64,
	view model.FolderView,
) (
	delta read.Delta,
	err error,
) {
	frame, err := EntityFrame(string(wire.KindFolder), view.ID, view)
	if err != nil {
		return read.Delta{}, err
	}
	return read.Delta{Source: folderSource, Seq: seq, Frame: frame}, nil
}

func (s *source) FolderRemoved(
	seq int64,
	id string,
) (
	delta read.Delta,
) {
	return read.Delta{Source: folderSource, Seq: seq, Frame: goneFrame(string(wire.KindFolder), id)}
}

func (s *source) ThreadPlaced(
	ctx context.Context,
	seq int64,
	view model.TreeThreadView,
) (
	delta read.Delta,
	err error,
) {
	frame, err := s.threadFrame(ctx, view)
	if err != nil {
		return read.Delta{}, err
	}
	return read.Delta{Source: threadSource, Seq: seq, Frame: frame}, nil
}

func (s *source) ThreadRemoved(
	seq int64,
	id string,
) (
	delta read.Delta,
) {
	return read.Delta{Source: threadSource, Seq: seq, Frame: goneFrame(ThreadKind, id)}
}

func (s *source) Signalled(
	fact event.Fact,
) (
	delta read.Delta,
) {
	return read.Delta{Frame: wire.Frame{
		T:    wire.FrameSignal,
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
