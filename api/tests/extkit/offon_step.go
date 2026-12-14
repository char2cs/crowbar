package extkit

import "context"

type offonStep struct {
	name  string
	run   func(context.Context, *HarnessSession, RerunSubject) error
	check func(rerunTree, rerunTree) error
}

func offonSteps() []offonStep {
	return []offonStep{
		{name: "disable", run: disabled},
		{name: "enable", run: ensured, check: sameShape},
		{name: "crash", run: restarted, check: sameShape},
		{name: "uninstall", run: uninstalled},
		{name: "reinstall", run: ensured, check: reclaimed},
	}
}
