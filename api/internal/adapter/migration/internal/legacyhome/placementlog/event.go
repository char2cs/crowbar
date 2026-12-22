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
		chats = append(chats, tree.Chat{
			ID:        id,
			Workspace: doc.Workspace,
			Placement: tree.Placement{ParentID: doc.ParentID, Order: doc.Order},
		})
		return nil
	})
	return chats, unread, err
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
