package probe

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const (
	stepVersion   = "version"
	semverPattern = `\d+\.\d+\.\d+`
	versionTail   = 120
)

func Version(
	ctx context.Context,
	l Host,
) step.Outcome {
	output, err := l.RunCLI(ctx, "--version")
	if err != nil {
		return step.Fail(stepVersion, fmt.Sprintf("%s --version: %v", l.Descriptor().Spawn.Cmd, err))
	}
	number := regexp.MustCompile(semverPattern).FindString(output)
	if number == "" {
		return step.Warn(stepVersion, "no version number in: "+process.Tail(output, versionTail))
	}
	if err := l.Runtime().Versions.CheckVersion(number); err != nil {
		return step.Fail(stepVersion, err.Error())
	}
	return step.Pass(stepVersion, versionLine(output, number))
}

func versionLine(
	output string,
	number string,
) string {
	for line := range strings.SplitSeq(output, "\n") {
		if strings.Contains(line, number) {
			return strings.TrimSpace(line)
		}
	}
	return number
}
