package terminal

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync/atomic"
)

type Input struct {
	line       *InputLine
	typed      *backlog
	listener   atomic.Pointer[func(line string)]
	interrupts chan struct{}
}

func NewInput(
	source io.Reader,
) (
	input *Input,
) {
	input = &Input{typed: newBacklog(), interrupts: make(chan struct{}, 1)}
	go input.pump(bufio.NewScanner(source))
	return input
}

func (i *Input) Next(
	ctx context.Context,
) (
	line string,
	ok bool,
) {
	return i.typed.next(ctx)
}

func (i *Input) NextIf(
	wanted func(line string) bool,
) (
	line string,
	ok bool,
) {
	return i.typed.takeIf(wanted)
}

func (i *Input) Await(
	ctx context.Context,
	words string,
) error {
	return i.typed.await(ctx, holds(words))
}

func (i *Input) Waiting() bool {
	return i.typed.waiting()
}

func (i *Input) Listen(
	listener func(line string),
) {
	i.listener.Store(&listener)
}

func (i *Input) pump(
	scanner *bufio.Scanner,
) {
	defer i.typed.end()
	for scanner.Scan() {
		i.typed.push(scanner.Text())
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
	for line, ok := i.NextIf(anyLine); ok; line, ok = i.NextIf(anyLine) {
		queued.WriteString(line)
	}
	return queued.String()
}

func anyLine(string) bool {
	return true
}
