package main

import (
	"errors"
	"io"
	"sync"
)

const (
	cookedLineEnd = "\n"
	rawLineEnd    = "\r\n"
)

type Screen struct {
	mutex   sync.Mutex
	out     io.Writer
	err     error
	lineEnd string
}

func NewScreen(
	out io.Writer,
) *Screen {
	return &Screen{out: out, lineEnd: cookedLineEnd}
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
	s.mutex.Lock()
	end := s.lineEnd
	s.mutex.Unlock()
	s.Print(text + end)
}

func (s *Screen) UseRawLines() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.lineEnd = rawLineEnd
}

func (s *Screen) Err() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.err
}
