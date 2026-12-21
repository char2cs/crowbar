package tree

import (
	"errors"
	"fmt"
	"reflect"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const eventPrefix = "folder."

var ErrUnchanged = errors.New("folder: edit leaves the tree unchanged")

type Edit struct {
	Space string
	Name  string
	Apply func(
		tree domaintree.Tree,
	) (
		domaintree.Tree,
		error,
	)
}

func (e Edit) AggregateID() string {
	return e.Space
}

func (e Edit) EventName() string {
	return eventPrefix + e.Name + "." + e.Space
}

func (e Edit) ShouldSnapshot() bool {
	return true
}

func (e Edit) Validate(
	current *ledger.Aggregate,
) error {
	if e.Space == "" {
		return fmt.Errorf("folder: %s: missing space: %w", e.Name, asynxModels.ErrValidation)
	}
	_, err := e.edited(e.base(current))
	return err
}

func (e Edit) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	base := e.base(current)
	edited, err := e.edited(base)
	if err != nil {
		return base
	}
	return edited
}

func (e Edit) base(
	current *ledger.Aggregate,
) ledger.Aggregate {
	if current == nil {
		return ledger.NewAggregate(e.Space)
	}
	return *current
}

func (e Edit) edited(
	aggregate ledger.Aggregate,
) (
	ledger.Aggregate,
	error,
) {
	tree, err := aggregate.Tree()
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: %s: %w", e.Name, err)
	}
	next, err := e.Apply(tree)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if reflect.DeepEqual(tree, next) {
		return aggregate, ErrUnchanged
	}
	return aggregate.WithTree(next), nil
}
