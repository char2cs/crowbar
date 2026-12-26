package main

import "io"

type Environment struct {
	Args   []string
	Lookup func(string) (string, bool)
	Stdin  io.Reader
	Stdout io.Writer
	PID    int
}
