package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

func FilterEnv(
	command launch.Command,
	variables []launch.Variable,
) (
	kept []launch.Variable,
) {
	return template.FilterEnv(command, variables)
}
