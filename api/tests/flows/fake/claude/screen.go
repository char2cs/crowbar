package main

import (
	"errors"
	"io"
	"sync"
)

const lineEnd = "\n"

type Screen struct {
	mutex sync.Mutex
	out   io.Writer
	err   error
}

func NewScreen(
	out io.Writer,
) *Screen {
	return &Screen{out: out}
}

func (s *Screen) Print(
	text string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	_, err := io.WriteString(s.out, text)
	s.err = errors.Join(s.err, err)
}

func (s *Screen) Line(
	text string,
) {
	s.Print(text + lineEnd)
}

func (s *Screen) Err() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.err
}
