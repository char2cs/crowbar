package testkit

import (
	"errors"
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
	behaviour, err := readScript(os.Getenv(fake.EnvScript))
	if err == nil {
		err = fakedaemon.Serve(string(behaviour))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return fakeServeFailed
	}
	return 0
}

func readScript(
	path string,
) (
	script []byte,
	err error,
) {
	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("read script: %w", err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	return dir.ReadFile(filepath.Base(path))
}
