package scenario

import (
	"errors"
	"fmt"
	"slices"
)

const (
	FaultKill9   = "kill9"
	FaultRestart = "restart"
	FaultNetDrop = "net-drop"
)

var ErrUnknownFault = errors.New("scenario: unknown fault kind")

type Fault struct {
	Kind string `yaml:"kind"`
	On   string `yaml:"on"`
}

func faultKinds() []string {
	return []string{FaultKill9, FaultRestart, FaultNetDrop}
}

func (f *Fault) Validate() error {
	if slices.Contains(faultKinds(), f.Kind) {
		return nil
	}
	return fmt.Errorf("validate fault: %q: %w", f.Kind, ErrUnknownFault)
}
