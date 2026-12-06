package codex

import (
	"bufio"
	"bytes"
	"context"
	"io"
)

func readLines(
	ctx context.Context,
	in io.Reader,
) (
	lines <-chan []byte,
) {
	feed := make(chan []byte)
	lines = feed
	go pump(ctx, in, feed)
	return lines
}

func pump(
	ctx context.Context,
	in io.Reader,
	lines chan<- []byte,
) {
	defer close(lines)
	reader := bufio.NewReader(in)
	for {
		line, err := reader.ReadBytes(lineBreak)
		if !deliver(ctx, lines, line) || err != nil {
			return
		}
	}
}

func deliver(
	ctx context.Context,
	lines chan<- []byte,
	line []byte,
) bool {
	if len(bytes.TrimSpace(line)) == 0 {
		return true
	}
	select {
	case lines <- line:
		return true
	case <-ctx.Done():
		return false
	}
}
