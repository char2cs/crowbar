package detach

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type DetachDeleteEmpty struct {
	Space   string
	Owner   folder.Owner
	Working threadview.Working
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
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachDeleteEmpty) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c DetachDeleteEmpty) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if c.Owner.IsUser() {
		return ledger.Aggregate{}, fmt.Errorf("folder: delete empty of %s: %w", c.Owner, owned.ErrUserOwner)
	}
	swept, err := c.sweep(tree)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: delete empty of %s: %w", c.Owner, err)
	}
	return aggregate.WithTree(swept), nil
}

func (c DetachDeleteEmpty) sweep(
	tree domaintree.Tree,
) (
	swept domaintree.Tree,
	err error,
) {
	swept = tree
	for {
		leaf, found := c.emptyLeaf(swept)
		if !found {
			return swept, nil
		}
		if swept, err = swept.RemoveFolder(leaf, c.Working); err != nil {
			return domaintree.Tree{}, err
		}
	}
}

func (c DetachDeleteEmpty) emptyLeaf(
	tree domaintree.Tree,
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
