package command

import (
	"errors"
	"fmt"
	"reflect"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const eventPrefix = "folder."

var ErrUnchanged = errors.New("folder: edit leaves the layout unchanged")

type treeEdit struct {
	space string
	name  string
	apply func(
		layout tree.Tree,
	) (
		tree.Tree,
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
	current *store.Aggregate,
) error {
	if e.space == "" {
		return fmt.Errorf("folder: %s: missing space: %w", e.name, asynxModels.ErrValidation)
	}
	_, err := e.edited(e.base(current))
	return err
}

func (e treeEdit) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	base := e.base(current)
	edited, err := e.edited(base)
	if err != nil {
		return base
	}
	return edited
}

func (e treeEdit) base(
	current *store.Aggregate,
) store.Aggregate {
	if current == nil {
		return store.NewAggregate(e.space)
	}
	return *current
}

func (e treeEdit) edited(
	aggregate store.Aggregate,
) (
	store.Aggregate,
	error,
) {
	layout, err := aggregate.Tree()
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: %s: %w", e.name, err)
	}
	next, err := e.apply(layout)
	if err != nil {
		return store.Aggregate{}, err
	}
	if reflect.DeepEqual(layout, next) {
		return aggregate, ErrUnchanged
	}
	return aggregate.WithTree(next), nil
}
