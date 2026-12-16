package main

import "io"

type Environment struct {
	Args   []string
	Stdout io.Writer
	Done   <-chan struct{}
}
