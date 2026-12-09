package tool

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	emptyArgs   = "{}"
	invalidArgs = "agenttools: arguments are not valid for this tool: %v"
)

func decode[T any](raw string) (
	args T,
	err error,
) {
	if strings.TrimSpace(raw) == "" {
		raw = emptyArgs
	}
	if err = json.Unmarshal([]byte(raw), &args); err != nil {
		return args, guest.Invalid(fmt.Sprintf(invalidArgs, err))
	}
	return args, nil
}
