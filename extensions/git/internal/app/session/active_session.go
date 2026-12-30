package session

import "github.com/char2cs/crowbar/extensions/guest/invocation"

type activeSession struct {
	call  invocation.Call
	hooks []func()
}

func New() Session {
	return &activeSession{}
}

func (s *activeSession) Current() invocation.Call {
	return s.call
}

func (s *activeSession) Enter(call invocation.Call) {
	s.call = call
	for _, hook := range s.hooks {
		hook()
	}
}

func (s *activeSession) OnEnter(hook func()) {
	s.hooks = append(s.hooks, hook)
}
