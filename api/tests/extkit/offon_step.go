package extkit

import "context"

type offonStep struct {
	name  string
	run   func(context.Context, *HarnessSession, RerunSubject) error
	check func(rerunTree, rerunTree) error
}

func offonSteps() []offonStep {
	return []offonStep{
		{name: "disable", run: disabled, check: unchecked},
		{name: "enable", run: ensured, check: sameShape},
		{name: "crash", run: restarted, check: sameShape},
		{name: "uninstall", run: uninstalled, check: unchecked},
		{name: "reinstall", run: ensured, check: reclaimed},
	}
}

func unchecked(
	rerunTree,
	rerunTree,
) error {
	return nil
}

func sameShape(
	before rerunTree,
	after rerunTree,
) error {
	return after.sameShape(before.shape())
}

func reclaimed(
	before rerunTree,
	after rerunTree,
) error {
	return before.reclaimed(after)
}

func restarted(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	return s.RestartExtension(ctx, subject.ID)
}
