package main

import (
	"bufio"
	"context"
	"io"
	"strings"
)

type Input struct {
	lines chan string
}

func NewInput(
	source io.Reader,
) (
	input *Input,
) {
	input = &Input{lines: make(chan string)}
	go input.pump(bufio.NewScanner(source))
	return input
}

func (i *Input) Next(
	ctx context.Context,
) (
	line string,
	ok bool,
) {
	select {
	case line, ok = <-i.lines:
		return strings.TrimSpace(line), ok
	case <-ctx.Done():
		return "", false
	}
}

func (i *Input) pump(
	scanner *bufio.Scanner,
) {
	defer close(i.lines)
	for scanner.Scan() {
		i.lines <- scanner.Text()
	}
}
