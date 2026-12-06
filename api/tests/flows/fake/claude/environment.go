package main

import (
	"io"
	"os"
)

type Environment struct {
	Args    []string
	Lookup  func(string) (string, bool)
	Cwd     string
	Stdin   io.Reader
	Stdout  io.Writer
	Sleeper Sleeper
}

func processEnvironment() Environment {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	return Environment{
		Args:    os.Args[1:],
		Lookup:  os.LookupEnv,
		Cwd:     cwd,
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Sleeper: Sleep,
	}
}
