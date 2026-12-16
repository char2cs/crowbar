package script

import (
	"errors"
	"fmt"
	"strings"
)

var ErrConflictingReceipt = errors.New("script: a receipt cannot be blank and absent at once")

type Receipt struct {
	Prefix string `yaml:"prefix"`
	Blank  bool   `yaml:"blank"`
	None   bool   `yaml:"none"`
}

func (r Receipt) Validate() error {
	if r.Blank && r.None {
		return fmt.Errorf("validate receipt: %w", ErrConflictingReceipt)
	}
	return nil
}

func (r Receipt) Words(
	prompt string,
) (
	words string,
	sent bool,
) {
	switch {
	case r.None:
		return "", false
	case r.Blank:
		return "", true
	}
	return r.Prefix + prompt, true
}

func (s Script) ReceiptFor(
	prompt string,
) (
	receipt Receipt,
	found bool,
) {
	step, found := s.find(KindReceipt, prompt)
	if !found {
		return Receipt{}, false
	}
	action, _ := step.Action.(*Receipt)
	return *action, true
}

func (s Script) Refuses(
	prompt string,
) bool {
	_, found := s.find(KindRefuse, prompt)
	return found
}

func (s Script) find(
	kind Kind,
	prompt string,
) (
	step Step,
	found bool,
) {
	for _, candidate := range s.Steps {
		if candidate.Kind == kind && candidate.AppliesTo(prompt) {
			return candidate, true
		}
	}
	return Step{}, false
}

func (s Step) AppliesTo(
	prompt string,
) bool {
	return strings.Contains(prompt, s.On)
}
