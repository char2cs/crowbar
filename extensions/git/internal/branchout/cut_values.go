package branchout

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type cutValues struct {
	Branch string `json:"branch"`
}

func decodeCutValues(raw string) (
	values cutValues,
	err error,
) {
	if raw == "" {
		return cutValues{}, nil
	}
	if err = codec.DecodeJSON([]byte(raw), &values); err != nil {
		return cutValues{}, problem.Invalid(fmt.Sprintf("branch-out values: %v", err))
	}
	return values, nil
}

func (v cutValues) encode() (
	encoded string,
	err error,
) {
	raw, err := codec.EncodeJSON(v)
	if err != nil {
		return "", fmt.Errorf("branchout: encode values: %w", err)
	}
	return string(raw), nil
}
