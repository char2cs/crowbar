package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/gitlink"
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
		return followingHead(w, spec, dispatcher), nil
	}
}

func followingHead(
	tree Proc,
	spec Spec,
	dispatcher subtree.Dispatcher,
) Proc {
	head, linked := gitlink.HeadOf(spec.Root)
	if spec.Report != model.ReportStale || !linked {
		return tree
	}
	return gitlink.NewProc(tree, head, func(change filechange.Type) {
		dispatcher.OnTreeChange(context.Background(), spec.Report, filechange.Event{Type: change, WsID: spec.Key})
	})
}
