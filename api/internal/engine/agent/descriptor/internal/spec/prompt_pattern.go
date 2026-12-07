package spec

import (
	"fmt"
	"regexp"
)

const promptValueGroup = "v"

type PromptPattern struct {
	re *regexp.Regexp
}

func (p *PromptPattern) UnmarshalYAML(unmarshal func(any) error) error {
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
	if re.SubexpIndex(promptValueGroup) < 0 {
		return fmt.Errorf("pattern %q: no (?P<%s>...) group", raw.Pattern, promptValueGroup)
	}
	p.re = re
	return nil
}

func (p *PromptPattern) Find(prompt string) string {
	if p == nil || p.re == nil {
		return ""
	}
	match := p.re.FindStringSubmatch(prompt)
	if match == nil {
		return ""
	}
	return match[p.re.SubexpIndex(promptValueGroup)]
}
