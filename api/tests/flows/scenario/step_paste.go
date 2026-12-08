package scenario

import (
	"errors"
	"fmt"
)

var ErrPasteSource = errors.New("scenario: paste needs exactly one of text or image")

type StepPaste struct {
	Text  string `yaml:"text"`
	Image string `yaml:"image"`
}

func (p *StepPaste) Validate() error {
	if (p.Text == "") == (p.Image == "") {
		return fmt.Errorf("validate paste: %w", ErrPasteSource)
	}
	return nil
}
