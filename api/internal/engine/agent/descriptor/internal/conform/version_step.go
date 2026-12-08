package conform

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

const (
	stepVersion   = "version"
	semverPattern = `\d+\.\d+\.\d+`
	versionTail   = 120
)

func (l *live) version(ctx context.Context) Step {
	output, err := l.runCLI(ctx, "--version")
	if err != nil {
		return fail(stepVersion, fmt.Sprintf("%s --version: %v", l.descriptor.Spawn.Cmd, err))
	}
	number := regexp.MustCompile(semverPattern).FindString(output)
	if number == "" {
		return warn(stepVersion, "no version number in: "+tail(output, versionTail))
	}
	if err := l.runtime.Versions.CheckVersion(number); err != nil {
		return fail(stepVersion, err.Error())
	}
	return pass(stepVersion, versionLine(output, number))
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
