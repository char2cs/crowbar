package engine

import (
	"bytes"
	"strings"
)

const (
	readyPrefix = "crowbar: ready address="
	lineBreak   = '\n'
)

type readyWriter struct {
	pending []byte
	address chan string
}

func newReadyWriter() *readyWriter {
	return &readyWriter{address: make(chan string, 1)}
}

func (w *readyWriter) Address() <-chan string {
	return w.address
}

func (w *readyWriter) Write(
	chunk []byte,
) (
	n int,
	err error,
) {
	w.pending = append(w.pending, chunk...)
	for {
		line, rest, found := bytes.Cut(w.pending, []byte{lineBreak})
		if !found {
			return len(chunk), nil
		}
		w.pending = rest
		w.offer(string(line))
	}
}

func (w *readyWriter) offer(
	line string,
) {
	address, isReady := strings.CutPrefix(strings.TrimSpace(line), readyPrefix)
	if !isReady {
		return
	}
	select {
	case w.address <- address:
	default:
	}
}
