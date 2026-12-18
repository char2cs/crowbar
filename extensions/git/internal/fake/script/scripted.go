package script

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

type Scripted struct {
	faults   *fault.Faults
	steps    []Step
	commands []process.Command
}

func NewScripted(faults *fault.Faults) *Scripted {
	return &Scripted{faults: faults}
}

func (s *Scripted) Script(steps ...Step) {
	s.steps = append(s.steps, steps...)
}

func (s *Scripted) Run(cmd process.Command) (
	child *process.Child,
	err error,
) {
	if err = s.faults.Trip(fault.CallProcessRun); err != nil {
		return nil, err
	}
	s.commands = append(s.commands, cmd)
	index := slices.IndexFunc(s.steps, func(step Step) bool {
		return step.answers(cmd)
	})
	if index < 0 {
		return nil, fault.NewError(fault.KindInvalid, "unscripted command: "+cmd.Template+" "+strings.Join(cmd.Args, " "))
	}
	step := s.steps[index]
	s.steps = slices.Delete(s.steps, index, index+1)
	if step.Failure != nil {
		return nil, *step.Failure
	}
	return process.NewChild(step.chunks(), step.Exit), nil
}

func (s *Scripted) Commands() []process.Command {
	return slices.Clone(s.commands)
}

func (s *Scripted) Unused() []Step {
	return slices.Clone(s.steps)
}
