package where

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type Values struct {
	Where  Where  `json:"where"`
	Name   string `json:"name"`
	Remote string `json:"remote"`
	Lock   bool   `json:"lock"`
}

func DecodeValues(raw string) (
	values Values,
	err error,
) {
	if raw != "" {
		if err = codec.DecodeJSON([]byte(raw), &values); err != nil {
			return Values{}, problem.Invalid(fmt.Sprintf("new thread values: %v", err))
		}
	}
	if values.Where == "" {
		values.Where = Worktree
	}
	return values, nil
}
