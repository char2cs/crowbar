package provision

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type Values struct {
	Where  Where  `json:"where"`
	Name   string `json:"name"`
	Remote string `json:"remote"`
	Lock   bool   `json:"lock"`
}

func decodeValues(raw string) (
	values Values,
	err error,
) {
	if raw != "" {
		if err = json.Unmarshal([]byte(raw), &values); err != nil {
			return Values{}, guest.Invalid(fmt.Sprintf("new thread values: %v", err))
		}
	}
	if values.Where == "" {
		values.Where = WhereWorktree
	}
	return values, nil
}
