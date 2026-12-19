package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

func CheckArgs(
	command launch.Command,
	args []string,
) (
	err error,
) {
	return template.CheckArgs(command, args)
}
