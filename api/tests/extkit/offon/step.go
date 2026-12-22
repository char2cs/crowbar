package offon

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

type offonStep struct {
	name  string
	run   func(context.Context, *session.Session, manifest.Subject) error
	check func(tree.Tree, tree.Tree) error
}

func offonSteps() []offonStep {
	return []offonStep{
		{name: "disable", run: install.Disabled, check: unchecked},
		{name: "enable", run: install.Ensured, check: sameShape},
		{name: "crash", run: restarted, check: sameShape},
		{name: "uninstall", run: install.Uninstalled, check: unchecked},
		{name: "reinstall", run: install.Ensured, check: reclaimed},
	}
}

func unchecked(
	tree.Tree,
	tree.Tree,
) error {
	return nil
}

func sameShape(
	before tree.Tree,
	after tree.Tree,
) error {
	return after.SameShape(before.Shape())
}

func reclaimed(
	before tree.Tree,
	after tree.Tree,
) error {
	return before.Reclaimed(after)
}

func restarted(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	return s.RestartExtension(ctx, subj.ID)
}
