package session

import "github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"

type activeSession struct {
	call invocation.Call
}

func New() Session {
	return &activeSession{}
}

func (s *activeSession) Current() invocation.Call {
	return s.call
}

func (s *activeSession) Enter(call invocation.Call) {
	s.call = call
}
