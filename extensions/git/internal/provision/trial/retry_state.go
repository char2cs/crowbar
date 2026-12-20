package trial

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const RetryKind = "provision"

type RetryState struct {
	Kind   string `json:"kind"`
	Branch string `json:"branch"`
	Sha    string `json:"sha"`
}

func DecodeRetryState(raw string) (
	state RetryState,
	err error,
) {
	if raw == "" {
		return RetryState{}, nil
	}
	if err = codec.DecodeJSON([]byte(raw), &state); err != nil {
		return RetryState{}, problem.Invalid(fmt.Sprintf("retry state: %v", err))
	}
	if state.Kind != RetryKind {
		return RetryState{}, problem.Invalid("retry state is not a provision state")
	}
	return state, nil
}

func (s RetryState) Encode() (
	encoded string,
	err error,
) {
	raw, err := codec.EncodeJSON(s)
	if err != nil {
		return "", fmt.Errorf("provision: encode retry state: %w", err)
	}
	return string(raw), nil
}
