package migration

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

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

const legacyTreeSchema = 1

type legacyEventPlacements struct {
	chats legacyLog[legacyChatDoc]
	tree  legacyLog[tree.Tree]
}

func NewLegacyEventPlacements(
	chatLogPath string,
	treeLogPath string,
) LegacyTreePlacements {
	return &legacyEventPlacements{
		chats: legacyLog[legacyChatDoc]{path: chatLogPath, upcast: keepChatPlacement},
		tree:  legacyLog[tree.Tree]{path: treeLogPath, upcast: keepTreeSchema},
	}
}

func (p *legacyEventPlacements) Chats(
	ctx context.Context,
) (
	chats []LegacyChat,
	unread []string,
	err error,
) {
	err = p.chats.replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[legacyChatDoc],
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
		chats = append(chats, LegacyChat{
			ID:        id,
			Workspace: doc.Workspace,
			Placement: tree.Placement{ParentID: doc.ParentID, Order: doc.Order},
		})
		return nil
	})
	return chats, unread, err
}

func (p *legacyEventPlacements) Nodes(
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

func (p *legacyEventPlacements) Folders(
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

func (p *legacyEventPlacements) trees(
	ctx context.Context,
) (
	trees []tree.Tree,
	err error,
) {
	err = p.tree.replay(ctx, func(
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
