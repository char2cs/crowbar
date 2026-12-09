package fake

import (
	"slices"
	"strings"
)

type Scripted struct {
	faults   *Faults
	steps    []Step
	commands []Command
}

func NewScripted(faults *Faults) *Scripted {
	return &Scripted{faults: faults}
}

func (s *Scripted) Script(steps ...Step) {
	s.steps = append(s.steps, steps...)
}

func (s *Scripted) Run(cmd Command) (
	child *Child,
	err error,
) {
	if err = s.faults.Trip(CallProcessRun); err != nil {
		return nil, err
	}
	s.commands = append(s.commands, cmd)
	index := slices.IndexFunc(s.steps, func(step Step) bool {
		return step.answers(cmd)
	})
	if index < 0 {
		return nil, NewError(KindInvalid, "unscripted command: "+cmd.Template+" "+strings.Join(cmd.Args, " "))
	}
	step := s.steps[index]
	s.steps = slices.Delete(s.steps, index, index+1)
	if step.Failure != nil {
		return nil, *step.Failure
	}
	return NewChild(step.chunks(), step.Exit), nil
}

func (s *Scripted) Commands() []Command {
	return slices.Clone(s.commands)
}

func (s *Scripted) Unused() []Step {
	return slices.Clone(s.steps)
}
