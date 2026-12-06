package main

import (
	"os"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
