package tree

import (
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func MarkRemoving(
	space string,
	id string,
) Edit {
	return Edit{
		Space: space,
		Name:  "removing",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.MarkRemoving(id)
		},
	}
}

func Lift(
	space string,
	id string,
	kept []thread.ID,
	was domaintree.Tree,
) Edit {
	return Edit{
		Space: space,
		Name:  "lifted",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.Lift(id, kept, was)
		},
	}
}

func RemoveSubtree(
	space string,
	id string,
	doomed []thread.ID,
) Edit {
	return Edit{
		Space: space,
		Name:  "subtree-removed",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.RemoveSubtree(id, doomed)
		},
	}
}

func UnmarkRemoving(
	space string,
	id string,
) Edit {
	return Edit{
		Space: space,
		Name:  "removal-abandoned",
		Apply: func(
			tree domaintree.Tree,
		) (
			domaintree.Tree,
			error,
		) {
			return tree.UnmarkRemoving(id)
		},
	}
}
