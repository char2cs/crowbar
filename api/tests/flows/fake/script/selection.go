package script

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

const EnvScript = "CROWBAR_FAKE_SCRIPT"

var ErrNoScript = errors.New("script: no script selected")

func FromEnv(
	lookup func(string) (string, bool),
) (
	selected Script,
	err error,
) {
	path, set := lookup(EnvScript)
	if !set || path == "" {
		return Script{}, fmt.Errorf("select script: %s: %w", EnvScript, ErrNoScript)
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Script{}, fmt.Errorf("select script: %s: %w", path, err)
	}
	return Parse(data)
}

func (s Script) ReceiptFor(
	prompt string,
) (
	receipt progress.Receipt,
	found bool,
) {
	step, found := s.find(contract.KindReceipt, prompt)
	if !found {
		return progress.Receipt{}, false
	}
	action, _ := step.Action.(*progress.Receipt)
	return *action, true
}

func (s Script) Refuses(
	prompt string,
) bool {
	_, found := s.find(contract.KindRefuse, prompt)
	return found
}

func (s Script) find(
	kind contract.Kind,
	prompt string,
) (
	step sequence.Step,
	found bool,
) {
	for _, candidate := range s.Steps {
		if candidate.Kind == kind && candidate.AppliesTo(prompt) {
			return candidate, true
		}
	}
	return sequence.Step{}, false
}
