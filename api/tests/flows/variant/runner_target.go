package variant

import (
	"fmt"
	"maps"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type runnerTarget struct {
	chat  string
	space string
}

func splitTarget(
	scope *Scope,
	call scenario.Call,
) (
	stripped scenario.Call,
	target runnerTarget,
	err error,
) {
	if _, found := call.Args[argChat]; !found {
		return call, target, ErrNoRunnerChat
	}
	stripped = call
	stripped.Args = maps.Clone(call.Args)
	for arg, into := range map[string]*string{argChat: &target.chat, argSpace: &target.space} {
		raw, found := call.Args[arg]
		if !found {
			continue
		}
		if *into, err = scope.ExpandText(fmt.Sprint(raw)); err != nil {
			return call, runnerTarget{}, err
		}
		delete(stripped.Args, arg)
	}
	return stripped, target, nil
}
