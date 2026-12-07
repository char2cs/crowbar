package scenario

import (
	"errors"
	"fmt"
)

var ErrNegativeExit = errors.New("scenario: negative exit code")

type CLICall struct {
	Args   []string `yaml:"args"`
	Stdin  string   `yaml:"stdin"`
	Exit   int      `yaml:"exit"`
	Stdout string   `yaml:"stdout"`
	Stderr string   `yaml:"stderr"`
}

func (c *CLICall) Validate() error {
	if len(c.Args) == 0 {
		return fmt.Errorf("validate cli args: %w", ErrMissingField)
	}
	if c.Exit < 0 {
		return fmt.Errorf("validate cli exit %d: %w", c.Exit, ErrNegativeExit)
	}
	return nil
}
