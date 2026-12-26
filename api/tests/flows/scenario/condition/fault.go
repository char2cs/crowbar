package condition

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	FaultKill9         = "kill9"
	FaultRestart       = "restart"
	FaultNetDrop       = "net-drop"
	FaultEngineError   = "engine-error"
	FaultCorruptLedger = "corrupt-ledger"

	minErrorStatus = 400
	maxErrorStatus = 599
)

var (
	ErrUnknownFault   = errors.New("scenario: unknown fault kind")
	ErrBadFaultFields = errors.New("scenario: engine-error needs op, a 4xx or 5xx status and times of at least one")
	ErrNoCorruptChat  = errors.New("scenario: corrupt-ledger needs the chat in on")
)

type Fault struct {
	Kind   string `yaml:"kind"`
	On     string `yaml:"on"`
	Op     string `yaml:"op"`
	Status int    `yaml:"status"`
	Times  int    `yaml:"times"`
}

func faultKinds() []string {
	return []string{FaultKill9, FaultRestart, FaultNetDrop, FaultEngineError, FaultCorruptLedger}
}

func (f *Fault) Validate() error {
	if !slices.Contains(faultKinds(), f.Kind) {
		return fmt.Errorf("validate fault: %q, allowed %s: %w", f.Kind, strings.Join(faultKinds(), ", "), ErrUnknownFault)
	}
	if f.Kind == FaultCorruptLedger && f.On == "" {
		return fmt.Errorf("validate fault %s: %w", f.Kind, ErrNoCorruptChat)
	}
	if f.Kind != FaultEngineError {
		return nil
	}
	validStatus := f.Status >= minErrorStatus && f.Status <= maxErrorStatus
	fieldsSet := f.Op != "" && f.Times >= 1
	if !fieldsSet || !validStatus {
		return fmt.Errorf("validate fault %s: op %q status %d times %d: %w", f.Kind, f.Op, f.Status, f.Times, ErrBadFaultFields)
	}
	return nil
}
