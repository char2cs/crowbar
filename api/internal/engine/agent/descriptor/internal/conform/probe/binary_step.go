package probe

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const stepBinary = "binary"

func Binary(
	_ context.Context,
	l Host,
) step.Outcome {
	command := l.Descriptor().Spawn.Cmd
	path := binpath.Resolve(command)
	if _, err := exec.LookPath(path); err != nil {
		return step.Fail(stepBinary, fmt.Sprintf("%s is not installed or not on PATH", command))
	}
	return step.Pass(stepBinary, path)
}
