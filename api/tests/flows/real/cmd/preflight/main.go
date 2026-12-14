package main

import (
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

const (
	argCount   = 2
	exitUsage  = 2
	homeArgPos = 1
)

func main() {
	if len(os.Args) != argCount {
		fmt.Fprintln(os.Stderr, "usage: preflight <isolated credential home>")
		os.Exit(exitUsage)
	}
	os.Exit(real.Report(os.Stdout, os.Args[homeArgPos], real.Providers()))
}
