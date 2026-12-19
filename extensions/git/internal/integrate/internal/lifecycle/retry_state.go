package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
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
	raw, err := codec.EncodeJSON(r)
	if err != nil {
		return "", fmt.Errorf("integrate: encode retry state: %w", err)
	}
	return string(raw), nil
}

func DecodeRetryState(raw string) (
	state retryState,
	err error,
) {
	if raw == "" {
		return retryState{}, nil
	}
	if err = codec.DecodeJSON([]byte(raw), &state); err != nil {
		return retryState{}, fmt.Errorf("integrate: retry state: %w", err)
	}
	return state, nil
}
