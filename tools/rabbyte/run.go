package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/check"
)

const (
	exitClean      = 0
	exitFindings   = 1
	exitUsage      = 2
	usage          = "usage: rabbyte <check> [--complete] [--allow <file>] <roots...>"
	minArgs        = 2
	completeFlag   = "complete"
	completeUsage  = "tree: also report directories of the RFC tree that do not exist"
	allowFlag      = "allow"
	allowUsage     = "nogit: file of permitted '<path> <identifier>' pairs"
	flagSetName    = "rabbyte"
	noAllowlistArg = ""
)

func run(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if len(args) < minArgs {
		return fail(stderr, usage)
	}
	options, roots, err := parse(args[1:])
	if err != nil {
		return fail(stderr, err.Error())
	}
	if len(roots) == 0 {
		return fail(stderr, usage)
	}
	findings, err := check.Run(args[0], options, roots)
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

func parse(args []string) (
	options check.Options,
	roots []string,
	err error,
) {
	flags := flag.NewFlagSet(flagSetName, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(&options.Complete, completeFlag, false, completeUsage)
	flags.StringVar(&options.Allowlist, allowFlag, noAllowlistArg, allowUsage)
	if err := flags.Parse(args); err != nil {
		return check.Options{}, nil, fmt.Errorf("%s: %w", usage, err)
	}
	return options, flags.Args(), nil
}

func fail(
	stderr io.Writer,
	message string,
) int {
	_, _ = fmt.Fprintln(stderr, message)
	return exitUsage
}
