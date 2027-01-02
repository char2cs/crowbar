package cutting

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type CutValues struct {
	Branch     string `json:"branch"`
	Repository string `json:"repository,omitempty"`
}

func DecodeCutValues(raw string) (
	values CutValues,
	err error,
) {
	if raw == "" {
		return CutValues{}, nil
	}
	if err = codec.DecodeJSON([]byte(raw), &values); err != nil {
		return CutValues{}, problem.Invalid(fmt.Sprintf("branch-out values: %v", err))
	}
	return values, nil
}

func (v CutValues) Encode() (
	encoded string,
	err error,
) {
	raw, err := codec.EncodeJSON(v)
	if err != nil {
		return "", fmt.Errorf("branchout: encode values: %w", err)
	}
	return string(raw), nil
}
