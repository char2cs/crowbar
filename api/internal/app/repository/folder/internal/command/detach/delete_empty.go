package detach

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type DeleteEmpty struct {
	Space   string
	Owner   folder.Owner
	Working threadview.Working
}

func (c DeleteEmpty) AggregateID() string {
	return c.Space
}

func (c DeleteEmpty) EventName() string {
	return "folder.empty-deleted." + c.Space
}

func (c DeleteEmpty) ShouldSnapshot() bool {
	return true
}

func (c DeleteEmpty) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DeleteEmpty) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c DeleteEmpty) next(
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

func (c DeleteEmpty) sweep(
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

func (c DeleteEmpty) emptyLeaf(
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
