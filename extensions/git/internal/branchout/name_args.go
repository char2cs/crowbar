package branchout

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type nameArgs struct {
	Name string `json:"name"`
}

func decodeName(raw string) (
	name string,
	err error,
) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	var args nameArgs
	if err = guest.DecodeJSON([]byte(raw), &args); err != nil {
		return "", guest.Invalid(fmt.Sprintf("arguments: %v", err))
	}
	return strings.TrimSpace(args.Name), nil
}
