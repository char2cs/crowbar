package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DetachDeleteEmpty struct {
	Space   string
	Owner   folder.Owner
	Working folder.Working
}

func (c DetachDeleteEmpty) AggregateID() string {
	return c.Space
}

func (c DetachDeleteEmpty) EventName() string {
	return "folder.empty-deleted." + c.Space
}

func (c DetachDeleteEmpty) ShouldSnapshot() bool {
	return true
}

func (c DetachDeleteEmpty) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachDeleteEmpty) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c DetachDeleteEmpty) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, tree, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	if c.Owner.IsUser() {
		return store.Aggregate{}, fmt.Errorf("folder: delete empty of %s: %w", c.Owner, ErrUserOwner)
	}
	swept, err := c.sweep(tree)
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: delete empty of %s: %w", c.Owner, err)
	}
	return aggregate.WithTree(swept), nil
}

func (c DetachDeleteEmpty) sweep(
	tree folder.Tree,
) (
	swept folder.Tree,
	err error,
) {
	swept = tree
	for {
		leaf, found := c.emptyLeaf(swept)
		if !found {
			return swept, nil
		}
		if swept, err = swept.RemoveFolder(leaf, c.Working); err != nil {
			return folder.Tree{}, err
		}
	}
}

func (c DetachDeleteEmpty) emptyLeaf(
	tree folder.Tree,
) (
	id string,
	found bool,
) {
	for _, stored := range tree.Folders() {
		empty := len(tree.Children(stored.ID)) == 0
		detachedOfOwner := stored.Owner() == c.Owner && stored.Detached
		if detachedOfOwner && empty {
			return stored.ID, true
		}
	}
	return "", false
}
