package icon

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type IconPut struct {
	Space string
	Owner folder.Owner
	ID    string
	Image []byte
}

func (c IconPut) AggregateID() string {
	return c.Space
}

func (c IconPut) EventName() string {
	return "folder.icon-put." + c.Space
}

func (c IconPut) ShouldSnapshot() bool {
	return true
}

func (c IconPut) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c IconPut) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c IconPut) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	updated, err := c.styled(tree)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: put icon of %s: %w", c.ID, err)
	}
	return aggregate.WithTree(updated), nil
}

func (c IconPut) styled(
	tree domaintree.Tree,
) (
	updated domaintree.Tree,
	err error,
) {
	stored, err := owned.OwnedByID(tree, c.Owner, c.ID)
	if err != nil {
		return domaintree.Tree{}, err
	}
	if len(c.Image) == 0 {
		return domaintree.Tree{}, ErrEmptyImage
	}
	ref := IconRef(c.Image)
	if stored.Style.Icon == ref {
		return tree, nil
	}
	return restyled(tree, stored, ref)
}

func restyled(
	tree domaintree.Tree,
	stored folder.Folder,
	ref string,
) (
	updated domaintree.Tree,
	err error,
) {
	style := stored.Style
	style.Icon = ref
	updated, err = tree.Update(stored.ID, domaintree.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     style,
		State:     stored.State,
		ForThread: stored.ForThread(),
	})
	if err != nil || !stored.Detached {
		return updated, err
	}
	return updated.Detach(stored.ID)
}
