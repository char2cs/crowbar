package broker

import "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"

func CheckProgram(
	command Command,
) (
	err error,
) {
	return template.CheckProgram(command)
}
