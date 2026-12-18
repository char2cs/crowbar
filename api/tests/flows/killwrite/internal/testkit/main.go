package testkit

import (
	"fmt"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
)

const (
	serveCommand    = "serve"
	fakeServeFailed = 6
)

func Main(
	m *testing.M,
) int {
	if len(os.Args) > 1 && os.Args[1] == serveCommand {
		return serve()
	}
	return m.Run()
}

func serve() int {
	if err := fakedaemon.Serve(os.Getenv(script.EnvScript)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return fakeServeFailed
	}
	return 0
}
