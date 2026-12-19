package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
)

func FilterEnv(
	command Command,
	variables []Variable,
) (
	kept []Variable,
) {
	return template.FilterEnv(command, variables)
}
