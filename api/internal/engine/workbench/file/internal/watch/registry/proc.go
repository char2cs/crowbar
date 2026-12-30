package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/gitlink"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

const wholeRoot = "."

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
		build := treeBuilder(spec, dispatcher, skipFor)
		if spec.Report != model.ReportStale {
			return build(spec.Root, subtree.Anchor{})
		}
		return follow.NewTree(spec.Root, build, lookout, rootChanges(spec, dispatcher))
	}
}

func lookout(
	_ string,
	anchor subtree.Anchor,
) (
	follow.Tree,
	error,
) {
	return subtree.NewLookout(anchor), nil
}

func treeBuilder(
	spec Spec,
	dispatcher subtree.Dispatcher,
	skipFor func(
		root string,
		patterns []string,
	) Matcher,
) func(
	root string,
	anchor subtree.Anchor,
) (
	follow.Tree,
	error,
) {
	return func(
		root string,
		anchor subtree.Anchor,
	) (
		follow.Tree,
		error,
	) {
		skip := skipFor(root, spec.IgnorePatterns)
		w, err := subtree.New(spec.Key, root, spec.IgnoreGlobs, skip, spec.Report, dispatcher, anchor)
		if err != nil {
			return nil, err
		}
		return followingHead(w, root, spec, dispatcher), nil
	}
}

func followingHead(
	tree Proc,
	root string,
	spec Spec,
	dispatcher subtree.Dispatcher,
) Proc {
	head, linked := gitlink.HeadOf(root)
	if spec.Report != model.ReportStale || !linked {
		return tree
	}
	return gitlink.NewProc(tree, head, func(change filechange.Type) {
		dispatcher.OnTreeChange(context.Background(), spec.Report, filechange.Event{Type: change, WsID: spec.Key})
	})
}

func rootChanges(
	spec Spec,
	dispatcher subtree.Dispatcher,
) func(change filechange.Type) {
	return func(change filechange.Type) {
		dispatcher.OnTreeChange(context.Background(), spec.Report, filechange.Event{
			Type:      change,
			Authority: document.AuthorityWorkspace,
			Path:      wholeRoot,
			WsID:      spec.Key,
		})
	}
}
