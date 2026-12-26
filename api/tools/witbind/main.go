package main

import (
	"fmt"
	"os"
)

const failureExitCode = 1

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failureExitCode)
	}
}
