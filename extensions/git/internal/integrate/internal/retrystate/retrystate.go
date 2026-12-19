package retrystate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const Kind = "integrate"

type state struct {
	Kind    string   `json:"kind"`
	Folders []string `json:"folders"`
}

func Encode(folders []string) (
	encoded string,
	err error,
) {
	raw, err := codec.EncodeJSON(state{Kind: Kind, Folders: folders})
	if err != nil {
		return "", fmt.Errorf("integrate: encode retry state: %w", err)
	}
	return string(raw), nil
}

func Decode(raw string) (
	folders []string,
	err error,
) {
	if raw == "" {
		return nil, nil
	}
	var decoded state
	if err = codec.DecodeJSON([]byte(raw), &decoded); err != nil {
		return nil, fmt.Errorf("integrate: retry state: %w", err)
	}
	return decoded.Folders, nil
}
