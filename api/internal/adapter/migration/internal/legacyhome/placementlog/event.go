package placementlog

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

const legacyTreeSchema = 1

type event struct {
	chats Log[Doc]
	tree  Log[tree.Tree]
}

func NewEvent(
	chatLogPath string,
	treeLogPath string,
) interface {
	Chats(ctx context.Context) (chats []tree.Chat, unread []string, err error)
	Nodes(ctx context.Context) ([]tree.Node, error)
	Folders(ctx context.Context) ([]tree.Folder, error)
	Places(ctx context.Context) (map[string]tree.Placement, error)
	Holders(ctx context.Context) (map[string]string, error)
} {
	return &event{
		chats: Log[Doc]{Path: chatLogPath, Upcast: KeepChatPlacement},
		tree:  Log[tree.Tree]{Path: treeLogPath, Upcast: keepTreeSchema},
	}
}

func (p *event) Chats(
	ctx context.Context,
) (
	chats []tree.Chat,
	unread []string,
	err error,
) {
	places, err := p.Places(ctx)
	if err != nil {
		return nil, nil, err
	}
	err = p.chats.Replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[Doc],
	) error {
		doc, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			slog.WarnContext(ctx, "migration: a chat's history does not replay", "chat_id", id, "err", getErr)
			unread = append(unread, id)
			return nil
		}
		chats = append(chats, chatOf(id, doc, places))
		return nil
	})
	return chats, unread, err
}

func chatOf(
	id string,
	doc Doc,
	places map[string]tree.Placement,
) (
	chat tree.Chat,
) {
	place, held := places[id]
	if !held {
		place = tree.Placement{ParentID: doc.ParentID, Order: doc.Order}
	}
	return tree.Chat{ID: id, Workspace: doc.Workspace, Placement: place}
}

func (p *event) Places(
	ctx context.Context,
) (
	places map[string]tree.Placement,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(trees, unplacedFirst)
	places = map[string]tree.Placement{}
	for _, t := range trees {
		maps.Copy(places, t.Chats)
		placeByNodes(places, t.Nodes)
	}
	return places, nil
}

func (p *event) Holders(
	ctx context.Context,
) (
	holders map[string]string,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	holders = map[string]string{}
	for _, t := range trees {
		if t.ProjectID == tree.Unplaced {
			continue
		}
		for id := range t.Chats {
			holders[id] = t.ProjectID
		}
	}
	return holders, nil
}

func placeByNodes(
	places map[string]tree.Placement,
	nodes map[string]tree.Node,
) {
	for id, n := range nodes {
		if n.Kind == tree.KindChat {
			places[id] = tree.Placement{ParentID: n.ParentID, Order: n.Order}
		}
	}
}

func unplacedFirst(
	a tree.Tree,
	b tree.Tree,
) int {
	if a.ProjectID == b.ProjectID {
		return 0
	}
	if a.ProjectID == tree.Unplaced {
		return -1
	}
	if b.ProjectID == tree.Unplaced {
		return 1
	}
	return 0
}

func (p *event) Nodes(
	ctx context.Context,
) (
	nodes []tree.Node,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range trees {
		nodes = slices.AppendSeq(nodes, maps.Values(t.Nodes))
	}
	slices.SortFunc(nodes, compareNodes)
	return nodes, nil
}

func (p *event) Folders(
	ctx context.Context,
) (
	folders []tree.Folder,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range trees {
		folders = slices.AppendSeq(folders, maps.Values(t.Folders))
	}
	slices.SortFunc(folders, compareFolders)
	return folders, nil
}

func (p *event) trees(
	ctx context.Context,
) (
	trees []tree.Tree,
	err error,
) {
	err = p.tree.Replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[tree.Tree],
	) error {
		t, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			return fmt.Errorf("migration: tree %s: %w", id, getErr)
		}
		trees = append(trees, t)
		return nil
	})
	return trees, err
}

func keepTreeSchema(
	builder *asynx.Builder[tree.Tree],
) {
	builder.WithSchemaVersion(legacyTreeSchema)
}

func compareNodes(
	a tree.Node,
	b tree.Node,
) int {
	return cmp.Compare(a.ID, b.ID)
}

func compareFolders(
	a tree.Folder,
	b tree.Folder,
) int {
	return cmp.Compare(a.ID, b.ID)
}

func ReadNodes(
	ctx context.Context,
	path string,
) (
	nodes []tree.Node,
	err error,
) {
	err = Log[tree.Node]{Path: path}.Replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[tree.Node],
	) error {
		n, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			return fmt.Errorf("migration: node %s: %w", id, getErr)
		}
		nodes = append(nodes, n)
		return nil
	})
	slices.SortFunc(nodes, compareNodes)
	return nodes, err
}
