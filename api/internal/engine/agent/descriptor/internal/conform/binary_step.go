package conform

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
)

const stepBinary = "binary"

func (l *live) binary(context.Context) Step {
	command := l.descriptor.Spawn.Cmd
	path := binpath.Resolve(command)
	if _, err := exec.LookPath(path); err != nil {
		return fail(stepBinary, fmt.Sprintf("%s is not installed or not on PATH", command))
	}
	return pass(stepBinary, path)
}
