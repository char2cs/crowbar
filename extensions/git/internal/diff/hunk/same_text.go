package hunk

import "github.com/char2cs/crowbar/extensions/git/internal/cli/output"

type SameText struct {
	rest    string
	differs bool
}

func NewSameText(text string) *SameText {
	return &SameText{rest: text}
}

func (s *SameText) Write(data []byte) (
	taken int,
	err error,
) {
	size := len(data)
	if size > len(s.rest) || s.rest[:size] != string(data) {
		s.differs = true
		return 0, output.ErrEnough
	}
	s.rest = s.rest[size:]
	return size, nil
}

func (s *SameText) Same() bool {
	return !s.differs && s.rest == ""
}
