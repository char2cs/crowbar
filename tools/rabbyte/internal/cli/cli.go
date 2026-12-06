package cli

import (
	"fmt"
	"io"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/check"
)

const (
	exitClean    = 0
	exitFindings = 1
	exitUsage    = 2
	usage        = "usage: rabbyte <check> <roots...>"
	minArgs      = 2
)

func Run(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if len(args) < minArgs {
		return fail(stderr, usage)
	}
	findings, err := check.Run(args[0], args[1:])
	if err != nil {
		return fail(stderr, err.Error())
	}
	for _, found := range findings {
		if _, err := fmt.Fprintln(stdout, found); err != nil {
			return fail(stderr, err.Error())
		}
	}
	if len(findings) > 0 {
		return exitFindings
	}
	return exitClean
}

func fail(
	stderr io.Writer,
	message string,
) int {
	_, _ = fmt.Fprintln(stderr, message)
	return exitUsage
}
