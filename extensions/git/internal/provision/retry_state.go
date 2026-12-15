package provision

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const RetryKind = "provision"

type RetryState struct {
	Kind   string `json:"kind"`
	Branch string `json:"branch"`
	Sha    string `json:"sha"`
}

func decodeRetryState(raw string) (
	state RetryState,
	err error,
) {
	if raw == "" {
		return RetryState{}, nil
	}
	if err = json.Unmarshal([]byte(raw), &state); err != nil {
		return RetryState{}, guest.Invalid(fmt.Sprintf("retry state: %v", err))
	}
	if state.Kind != RetryKind {
		return RetryState{}, guest.Invalid("retry state is not a provision state")
	}
	return state, nil
}

func (s RetryState) encode() (
	encoded string,
	err error,
) {
	raw, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("provision: encode retry state: %w", err)
	}
	return string(raw), nil
}
