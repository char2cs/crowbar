package terminal

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync/atomic"
)

const queueDepth = 64

type Input struct {
	line       *InputLine
	lines      chan string
	kept       []string
	listener   atomic.Pointer[func(line string)]
	interrupts chan struct{}
}

func NewInput(
	source io.Reader,
) (
	input *Input,
) {
	input = &Input{lines: make(chan string, queueDepth), interrupts: make(chan struct{}, 1)}
	go input.pump(bufio.NewScanner(source))
	return input
}

func (i *Input) Next(
	ctx context.Context,
) (
	line string,
	ok bool,
) {
	if len(i.kept) > 0 {
		line, i.kept = i.kept[0], i.kept[1:]
		return line, true
	}
	select {
	case line, ok = <-i.lines:
		return strings.TrimSpace(line), ok
	case <-ctx.Done():
		return "", false
	}
}

func (i *Input) NextIf(
	wanted func(line string) bool,
) (
	line string,
	ok bool,
) {
	line, ok = i.nextQueued()
	line = strings.TrimSpace(line)
	if ok && !wanted(line) {
		i.kept = append(i.kept, line)
		return "", false
	}
	return line, ok
}

func (i *Input) Waiting() bool {
	return len(i.kept)+len(i.lines) > 0
}

func (i *Input) Listen(
	listener func(line string),
) {
	i.listener.Store(&listener)
}

func (i *Input) pump(
	scanner *bufio.Scanner,
) {
	defer close(i.lines)
	for scanner.Scan() {
		i.lines <- scanner.Text()
	}
}

func (i *Input) Interrupts() <-chan struct{} {
	return i.interrupts
}

func (i *Input) DiscardInterrupt() {
	select {
	case <-i.interrupts:
	default:
	}
}

func (i *Input) Drain() string {
	var queued strings.Builder
	for line, ok := i.nextQueued(); ok; line, ok = i.nextQueued() {
		queued.WriteString(strings.TrimSpace(line))
	}
	return queued.String()
}

func (i *Input) nextQueued() (
	line string,
	ok bool,
) {
	select {
	case next, open := <-i.lines:
		return next, open
	default:
		return "", false
	}
}
