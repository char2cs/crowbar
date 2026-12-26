package space

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

const (
	folderSource = "folder"
	threadSource = "agents"
)

type Source struct {
	tree    Tree
	threads Threads
}

func NewSource(
	tree Tree,
	threads Threads,
) *Source {
	return &Source{tree: tree, threads: threads}
}

func (s *Source) Read(
	ctx context.Context,
	space string,
) (
	snap topic.Snapshot,
	err error,
) {
	snapshot, err := s.tree.Tree(ctx, space)
	if err != nil {
		return topic.Snapshot{}, fmt.Errorf("stream: space %s tree: %w", space, err)
	}
	for _, view := range snapshot.Tree.Folders {
		frame, err := EntityFrame(string(wire.KindFolder), view.ID, view)
		if err != nil {
			return topic.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	for _, view := range snapshot.Tree.Threads {
		frame, found, err := s.threadFrame(ctx, view)
		if err != nil {
			return topic.Snapshot{}, err
		}
		if found {
			snap.Frames = append(snap.Frames, frame)
		}
	}
	snap.Cursor = topic.Cursor{folderSource: snapshot.Offsets.Folders, threadSource: snapshot.Offsets.Threads}
	return snap, nil
}

func (s *Source) FolderUpserted(
	seq int64,
	view folderview.View,
) (
	delta topic.Delta,
	err error,
) {
	frame, err := EntityFrame(string(wire.KindFolder), view.ID, view)
	if err != nil {
		return topic.Delta{}, err
	}
	return topic.Delta{Source: folderSource, Seq: seq, Frame: frame}, nil
}

func (s *Source) FolderRemoved(
	seq int64,
	id string,
) (
	delta topic.Delta,
) {
	return topic.Delta{Source: folderSource, Seq: seq, Frame: goneFrame(string(wire.KindFolder), id)}
}

func (s *Source) ThreadPlaced(
	ctx context.Context,
	fact event.Fact,
	view folderview.ThreadView,
) (
	delta topic.Delta,
	err error,
) {
	frame, _, err := s.threadFrame(ctx, view)
	if err != nil {
		return topic.Delta{}, err
	}
	return topic.Delta{Source: fact.Source, Seq: fact.Seq, Frame: frame}, nil
}

func (s *Source) ThreadRemoved(
	fact event.Fact,
) (
	delta topic.Delta,
) {
	return topic.Delta{Source: fact.Source, Seq: fact.Seq, Frame: goneFrame(string(wire.KindThread), fact.Target)}
}

func (s *Source) Signalled(
	fact event.Fact,
) (
	delta topic.Delta,
) {
	return topic.Delta{Frame: wire.Frame{
		T:    wire.FrameSignal,
		Kind: string(fact.Name),
		ID:   fact.Target,
		Data: fact.Payload,
	}}
}

func (s *Source) Emitted(
	fact event.Fact,
) (
	delta topic.Delta,
	err error,
) {
	data, err := json.Marshal(struct {
		Name    string          `json:"name"`
		Payload json.RawMessage `json:"payload"`
	}{Name: string(fact.Name), Payload: fact.Payload})
	if err != nil {
		return topic.Delta{}, fmt.Errorf("stream: encode %s of %s: %w", fact.Name, fact.Target, err)
	}
	return topic.Delta{Frame: wire.Frame{
		T:    wire.FrameSignal,
		Kind: wire.SignalExtensionEvent,
		ID:   fact.Target,
		Data: data,
	}}, nil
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
