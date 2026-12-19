package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/tree"
)

type Proc interface {
	Start(
		ctx context.Context,
	) error
	Stop()
}

type ProcFactory func(
	spec Spec,
) (Proc, error)

func NewTreeProcs(
	dispatcher tree.Dispatcher,
	matchers Matchers,
) ProcFactory {
	return func(
		spec Spec,
	) (
		Proc,
		error,
	) {
		skip := matchers.Skip(spec.Root, spec.IgnorePatterns)
		w, err := tree.New(spec.Key, spec.Root, spec.IgnoreGlobs, skip, dispatcher)
		if err != nil {
			return nil, err
		}
		return w, nil
	}
}
