package spec

import (
	"fmt"
	"regexp"
	"strconv"
)

const (
	taskIDGroup       = "id"
	taskStatusGroup   = "status"
	taskExitCodeGroup = "exit_code"
)

type TaskPattern struct {
	re *regexp.Regexp
}

func (p *TaskPattern) UnmarshalYAML(unmarshal func(any) error) error {
	var raw struct {
		Pattern string `yaml:"pattern"`
	}
	if err := unmarshal(&raw); err != nil {
		return err
	}
	re, err := regexp.Compile(raw.Pattern)
	if err != nil {
		return fmt.Errorf("pattern %q: %w", raw.Pattern, err)
	}
	if re.SubexpIndex(taskIDGroup) < 0 {
		return fmt.Errorf("pattern %q: no (?P<%s>...) group", raw.Pattern, taskIDGroup)
	}
	p.re = re
	return nil
}

func (p TaskPattern) Valid() bool { return p.re != nil }

func (p TaskPattern) FindAll(prompt string) (refs []TaskRef) {
	if p.re == nil {
		return nil
	}
	for _, match := range p.re.FindAllStringSubmatch(prompt, -1) {
		refs = append(refs, p.refOf(match))
	}
	return refs
}

func (p TaskPattern) refOf(match []string) (ref TaskRef) {
	ref = TaskRef{ID: match[p.re.SubexpIndex(taskIDGroup)]}
	if index := p.re.SubexpIndex(taskStatusGroup); index >= 0 {
		ref.Status = match[index]
	}
	if index := p.re.SubexpIndex(taskExitCodeGroup); index >= 0 {
		ref.ExitCode = parseExitCode(match[index])
	}
	return ref
}

func parseExitCode(text string) *int {
	code, err := strconv.Atoi(text)
	if err != nil {
		return nil
	}
	return &code
}
