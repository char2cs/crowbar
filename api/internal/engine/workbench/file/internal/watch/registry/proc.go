package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

type Proc interface {
	Start(
		ctx context.Context,
	) error
	Retire()
	Stop()
}

func NewTreeProcs(
	dispatcher subtree.Dispatcher,
	skipFor func(
		root string,
		patterns []string,
	) Matcher,
) func(
	spec Spec,
) (
	Proc,
	error,
) {
	return func(
		spec Spec,
	) (
		Proc,
		error,
	) {
		skip := skipFor(spec.Root, spec.IgnorePatterns)
		w, err := subtree.New(spec.Key, spec.Root, spec.IgnoreGlobs, skip, spec.Report, dispatcher)
		if err != nil {
			return nil, err
		}
		return w, nil
	}
}
