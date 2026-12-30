package carried

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	EnvFirst   = "CROWBAR_CARRIED_FIRST"
	EnvUpdate  = "CROWBAR_CARRIED_UPDATE"
	EnvWidened = "CROWBAR_CARRIED_WIDENED"
)

var ErrIncomplete = errors.New("carried: not every binary is configured")

type Config struct {
	First   daemon.Binary
	Update  daemon.Binary
	Widened daemon.Binary
}

func ConfigFromEnv(
	lookup func(string) string,
) (
	config Config,
	err error,
) {
	first, update, widened := lookup(EnvFirst), lookup(EnvUpdate), lookup(EnvWidened)
	missing := first == "" || update == "" || widened == ""
	if missing {
		return Config{}, fmt.Errorf("set %s, %s and %s: %w", EnvFirst, EnvUpdate, EnvWidened, ErrIncomplete)
	}
	return Config{
		First:   daemon.Binary{Path: first},
		Update:  daemon.Binary{Path: update},
		Widened: daemon.Binary{Path: widened},
	}, nil
}
