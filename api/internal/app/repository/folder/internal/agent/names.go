package agent

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Names struct {
	look   store.Lookup
	spaces spot.Roots
}

func NewNames(
	look store.Lookup,
	spaces spot.Roots,
) *Names {
	return &Names{look: look, spaces: spaces}
}

func (n *Names) PlaceName(
	ctx context.Context,
	thread domainthread.ID,
	folderID string,
) (
	name string,
	err error,
) {
	held, err := n.look.OfThread(ctx, thread)
	if errors.Is(err, store.ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: name of a place for %s: %w", thread, err)
	}
	if folderID != "" {
		stored, _ := held.Tree.Folder(folderID)
		return cmp.Or(stored.Style.Label, stored.OwnerKey), nil
	}
	space, err := n.spaces.Get(ctx, held.Tree.Space())
	if err != nil {
		return "", fmt.Errorf("folder repository: name of space %s: %w", held.Tree.Space(), err)
	}
	return space.Name, nil
}
