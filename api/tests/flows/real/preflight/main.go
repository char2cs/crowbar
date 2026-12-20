package main

import (
	"fmt"
	"io"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

func main() {
	os.Exit(execute(os.Args, os.Stdout, os.Stderr))
}

func execute(
	args []string,
	out io.Writer,
	errs io.Writer,
) int {
	if len(args) != argCount {
		if _, err := fmt.Fprintln(errs, usageLine); err != nil {
			return exitUsage
		}
		return exitUsage
	}
	return real.Report(out, args[homeArgPos], real.Providers())
}
