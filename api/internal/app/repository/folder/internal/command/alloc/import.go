package alloc

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Import struct {
	Folder     folder.Folder
	Allocation string
}

func (c Import) AggregateID() string {
	return c.Folder.Space
}

func (c Import) EventName() string {
	return "folder.imported." + c.Folder.Space
}

func (c Import) ShouldSnapshot() bool {
	return true
}

func (c Import) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c Import) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Folder.Space)
	}
	return next
}

func (c Import) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	if c.Folder.Space == "" {
		return ledger.Aggregate{}, fmt.Errorf("folder: import %s: missing space: %w", c.Folder.ID, asynxModels.ErrValidation)
	}
	aggregate, tree, err := owned.Load(current, c.Folder.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if aggregate, err = c.allocated(aggregate); err != nil {
		return ledger.Aggregate{}, err
	}
	if _, held := tree.Folder(c.Folder.ID); held {
		return aggregate, nil
	}
	inserted, err := tree.InsertFolder(c.Folder, c.Folder.Order)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: import %s: %w", c.Folder.ID, err)
	}
	return aggregate.WithTree(inserted), nil
}

func (c Import) allocated(
	aggregate ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	if c.Allocation == "" {
		return aggregate, nil
	}
	owner := c.Folder.Owner()
	if owner.IsUser() {
		return ledger.Aggregate{}, fmt.Errorf("folder: import %s: %w", c.Folder.ID, owned.ErrUserOwner)
	}
	register := Register{Space: c.Folder.Space, Extension: owner.String(), Path: c.Allocation}
	return register.next(&aggregate)
}
