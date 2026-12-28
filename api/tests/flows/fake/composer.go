package fake

import "strings"

type Composer struct {
	Ghost    string            `yaml:"ghost"`
	Suggests map[string]string `yaml:"suggests"`

	AnnouncesOn *string `yaml:"announces_on"`
}

func (c *Composer) Announces(
	prompt string,
) bool {
	return c != nil && c.AnnouncesOn != nil && strings.Contains(prompt, *c.AnnouncesOn)
}
