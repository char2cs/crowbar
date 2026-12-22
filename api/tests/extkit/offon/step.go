package offon

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

type offonStep struct {
	name  string
	run   func(context.Context, *session.Session, subject.Subject) error
	check func(tree.Tree, tree.Tree) error
}

func offonSteps() []offonStep {
	return []offonStep{
		{name: "disable", run: lifecycle.Disabled, check: unchecked},
		{name: "enable", run: lifecycle.Ensured, check: sameShape},
		{name: "crash", run: restarted, check: sameShape},
		{name: "uninstall", run: lifecycle.Uninstalled, check: unchecked},
		{name: "reinstall", run: lifecycle.Ensured, check: reclaimed},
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
	subj subject.Subject,
) error {
	return s.RestartExtension(ctx, subj.ID)
}
