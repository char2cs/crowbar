package progress

import (
	"errors"
	"fmt"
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
