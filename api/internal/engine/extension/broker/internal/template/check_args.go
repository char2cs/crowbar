package template

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const assignment = "="

func (c Command) CheckArgs(
	args []string,
) (err error) {
	for i, arg := range args {
		if c.denies(arg) && !c.allowsConfigAfter(args, i) {
			return model.Invalid{Reason: "argument " + arg + " is not allowed"}
		}
	}
	return nil
}

func (c Command) denies(
	arg string,
) (denied bool) {
	return slices.ContainsFunc(c.DenyArgs, func(entry string) bool {
		return arg == entry || strings.HasPrefix(arg, entry+assignment)
	})
}

func (c Command) allowsConfigAfter(
	args []string,
	index int,
) (allowed bool) {
	if !slices.Contains(c.DenyArgs, args[index]) {
		return false
	}
	next := index + 1
	return next < len(args) && slices.Contains(c.AllowConfig, args[next])
}
