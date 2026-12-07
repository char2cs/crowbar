package shell

import (
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	EnvBinary   = "CROWBAR_FLOWS_SHELL"
	EnvXvfb     = "CROWBAR_FLOWS_XVFB"
	EnvPanesDir = "CROWBAR_FLOWS_PANES_DIR"
	EnvPane     = "CROWBAR_FLOWS_PANE"
)

type Config struct {
	Binary    string
	Xvfb      string
	APIBinary string
	PanesDir  string
	Pane      string
	Env       map[string]string
	Timeouts  engine.Timeouts
}

func ConfigFromEnv(
	lookup func(string) string,
	api engine.Binary,
	timeouts engine.Timeouts,
) Config {
	return Config{
		Binary:    strings.TrimSpace(lookup(EnvBinary)),
		Xvfb:      strings.TrimSpace(lookup(EnvXvfb)),
		APIBinary: api.Path,
		PanesDir:  strings.TrimSpace(lookup(EnvPanesDir)),
		Pane:      strings.TrimSpace(lookup(EnvPane)),
		Timeouts:  timeouts,
	}
}
