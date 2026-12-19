package invoke

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	emptyArgs   = "{}"
	invalidArgs = "agenttools: arguments are not valid for this tool: %v"
)

func Decode[T any](raw string) (
	args T,
	err error,
) {
	if strings.TrimSpace(raw) == "" {
		raw = emptyArgs
	}
	if err = codec.DecodeJSON([]byte(raw), &args); err != nil {
		return args, problem.Invalid(fmt.Sprintf(invalidArgs, err))
	}
	return args, nil
}
