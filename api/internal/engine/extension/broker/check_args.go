package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
)

func CheckArgs(
	command Command,
	args []string,
) (
	err error,
) {
	return template.CheckArgs(command, args)
}
