package migration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type legacyEventPlacements struct {
	chats legacyLog[legacyChatDoc]
	nodes legacyLog[legacyNodeDoc]
}

func NewLegacyEventPlacements(
	chatLogPath string,
	nodeLogPath string,
) LegacyPlacements {
	return &legacyEventPlacements{
		chats: legacyLog[legacyChatDoc]{path: chatLogPath, upcast: keepChatPlacement},
		nodes: legacyLog[legacyNodeDoc]{path: nodeLogPath},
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
	err = p.nodes.replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[legacyNodeDoc],
	) error {
		doc, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			return fmt.Errorf("migration: node %s: %w", id, getErr)
		}
		kind, kindErr := tree.KindOf(doc.Kind)
		if kindErr != nil {
			return fmt.Errorf("migration: node %s: %w", id, kindErr)
		}
		nodes = append(nodes, tree.Node{ID: doc.ID, Kind: kind, ParentID: doc.ParentID, Order: doc.Order})
		return nil
	})
	return nodes, err
}
