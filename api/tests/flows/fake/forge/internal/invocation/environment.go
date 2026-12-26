package invocation

import (
	"io"
	"os"
	"path/filepath"
)

type Environment struct {
	Name   string
	Args   []string
	Lookup func(string) (string, bool)
	Home   string
	Stdout io.Writer
	Stderr io.Writer
}

func ProcessEnvironment() Environment {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return Environment{
		Name:   filepath.Base(os.Args[0]),
		Args:   os.Args[1:],
		Lookup: os.LookupEnv,
		Home:   home,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}
