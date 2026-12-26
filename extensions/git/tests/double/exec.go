package double

import (
	"errors"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type Exec struct {
	Replies map[string]run.Output
	Errs    map[string]error
	Calls   []run.Call
}

func NewExec() *Exec {
	return &Exec{Replies: map[string]run.Output{}, Errs: map[string]error{}}
}

func KeyOf(call run.Call) string {
	return call.Tool + " " + strings.Join(call.Args, " ")
}

func (s *Exec) Run(call run.Call) (
	out run.Output,
	err error,
) {
	s.Calls = append(s.Calls, call)
	key := KeyOf(call)
	if failure, failing := s.Errs[key]; failing {
		return run.Output{}, failure
	}
	reply, scripted := s.Replies[key]
	if !scripted {
		return run.Output{}, errors.New("unscripted call: " + key)
	}
	return reply, nil
}

func (s *Exec) Ok(
	key string,
	stdout string,
) {
	s.Replies[key] = run.Output{Stdout: stdout}
}

func (s *Exec) Exit(
	key string,
	stderr string,
) {
	s.Replies[key] = run.Output{Stderr: stderr, ExitCode: 1}
}

func (s *Exec) Missing(key string) {
	s.Errs[key] = errors.New("executable file not found")
}

func (s *Exec) Count(key string) (total int) {
	for _, call := range s.Calls {
		if KeyOf(call) == key {
			total++
		}
	}
	return total
}
