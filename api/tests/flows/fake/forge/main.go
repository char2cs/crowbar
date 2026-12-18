package main

import (
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"
	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/run"
)

func main() {
	os.Exit(run.Run(invocation.ProcessEnvironment()))
}
