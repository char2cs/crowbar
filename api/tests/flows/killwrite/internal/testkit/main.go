package testkit

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
)

const (
	serveCommand    = "serve"
	pathsCommand    = "paths"
	pathsHomeDir    = "fake-crowbar"
	pathsReportFmt  = "{\"home\":%q}\n"
	fakeServeFailed = 6
)

func Main(
	m *testing.M,
) int {
	if len(os.Args) > 1 && os.Args[1] == serveCommand {
		return serve()
	}
	if len(os.Args) > 1 && os.Args[1] == pathsCommand {
		return paths()
	}
	return m.Run()
}

func paths() int {
	fmt.Printf(pathsReportFmt, filepath.Join(os.Getenv("HOME"), pathsHomeDir))
	return 0
}

func serve() int {
	if err := fakedaemon.Serve(os.Getenv(fake.EnvScript)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return fakeServeFailed
	}
	return 0
}
