package template

import (
	"slices"
	"strings"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

const (
	pathVariable  = "PATH"
	loaderPrefix  = "LD_"
	dyldPrefix    = "DYLD_"
	commandSuffix = "_COMMAND"
)

func FilterEnv(
	c brokermodel.Command,
	variables []brokermodel.Variable,
) (kept []brokermodel.Variable) {
	for _, variable := range variables {
		if slices.Contains(c.Env, variable.Name) && !alwaysDropped(variable.Name) {
			kept = append(kept, variable)
		}
	}
	return kept
}

func alwaysDropped(
	name string,
) (dropped bool) {
	return name == pathVariable ||
		strings.HasPrefix(name, loaderPrefix) ||
		strings.HasPrefix(name, dyldPrefix) ||
		strings.HasSuffix(name, commandSuffix)
}
