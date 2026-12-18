package branchout

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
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
	if err = codec.DecodeJSON([]byte(raw), &args); err != nil {
		return "", problem.Invalid(fmt.Sprintf("arguments: %v", err))
	}
	return strings.TrimSpace(args.Name), nil
}
