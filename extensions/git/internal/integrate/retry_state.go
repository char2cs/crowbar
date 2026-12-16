package integrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const RetryKind = "integrate"

type retryState struct {
	Kind    string   `json:"kind"`
	Folders []string `json:"folders"`
}

func (r retryState) encode() (
	encoded string,
	err error,
) {
	raw, err := guest.EncodeJSON(r)
	if err != nil {
		return "", fmt.Errorf("integrate: encode retry state: %w", err)
	}
	return string(raw), nil
}

func decodeRetryState(raw string) (
	state retryState,
	err error,
) {
	if raw == "" {
		return retryState{}, nil
	}
	if err = guest.DecodeJSON([]byte(raw), &state); err != nil {
		return retryState{}, fmt.Errorf("integrate: retry state: %w", err)
	}
	return state, nil
}
