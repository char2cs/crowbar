package command

import (
	"errors"
	"fmt"
	"reflect"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const eventPrefix = "folder."

var ErrUnchanged = errors.New("folder: edit leaves the tree unchanged")

type treeEdit struct {
	space string
	name  string
	apply func(
		tree folder.Tree,
	) (
		folder.Tree,
		error,
	)
}

func (e treeEdit) AggregateID() string {
	return e.space
}

func (e treeEdit) EventName() string {
	return eventPrefix + e.name + "." + e.space
}

func (e treeEdit) ShouldSnapshot() bool {
	return true
}

func (e treeEdit) Validate(
	current *ledger.Aggregate,
) error {
	if e.space == "" {
		return fmt.Errorf("folder: %s: missing space: %w", e.name, asynxModels.ErrValidation)
	}
	_, err := e.edited(e.base(current))
	return err
}

func (e treeEdit) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	base := e.base(current)
	edited, err := e.edited(base)
	if err != nil {
		return base
	}
	return edited
}

func (e treeEdit) base(
	current *ledger.Aggregate,
) ledger.Aggregate {
	if current == nil {
		return ledger.NewAggregate(e.space)
	}
	return *current
}

func (e treeEdit) edited(
	aggregate ledger.Aggregate,
) (
	ledger.Aggregate,
	error,
) {
	tree, err := aggregate.Tree()
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: %s: %w", e.name, err)
	}
	next, err := e.apply(tree)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if reflect.DeepEqual(tree, next) {
		return aggregate, ErrUnchanged
	}
	return aggregate.WithTree(next), nil
}
