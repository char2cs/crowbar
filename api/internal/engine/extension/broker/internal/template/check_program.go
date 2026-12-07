package template

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	currentDir    = "."
	parentDir     = ".."
	pathSeparator = "/"
)

func (c Command) CheckProgram() (err error) {
	program := c.Program
	notBare := program == "" ||
		program == currentDir ||
		program == parentDir ||
		strings.Contains(program, pathSeparator) ||
		strings.TrimSpace(program) != program
	if notBare {
		return model.Invalid{Reason: "program must be a bare name"}
	}
	return nil
}
