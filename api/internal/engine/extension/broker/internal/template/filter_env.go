package template

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

const (
	pathVariable  = "PATH"
	loaderPrefix  = "LD_"
	dyldPrefix    = "DYLD_"
	commandSuffix = "_COMMAND"
)

func FilterEnv(
	c launch.Command,
	variables []launch.Variable,
) (kept []launch.Variable) {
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
