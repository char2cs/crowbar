package template

import (
	"slices"
	"strings"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const assignment = "="

func CheckArgs(
	c brokermodel.Command,
	args []string,
) (err error) {
	for i, arg := range args {
		if denies(c, arg) && !allowsConfigAfter(c, args, i) {
			return fault.Invalid{Reason: "argument " + arg + " is not allowed"}
		}
	}
	return nil
}

func denies(
	c brokermodel.Command,
	arg string,
) (denied bool) {
	return slices.ContainsFunc(c.DenyArgs, func(entry string) bool {
		return arg == entry || strings.HasPrefix(arg, entry+assignment)
	})
}

func allowsConfigAfter(
	c brokermodel.Command,
	args []string,
	index int,
) (allowed bool) {
	if !slices.Contains(c.DenyArgs, args[index]) {
		return false
	}
	next := index + 1
	return next < len(args) && slices.Contains(c.AllowConfig, args[next])
}
